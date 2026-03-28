package rag

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"
)

const ingestBatchRows = 80

// RunIncrementalIngest embeds new/changed integration rows into rag_chunks and advances watermarks.
func RunIncrementalIngest(ctx context.Context, db *sql.DB, emb Embedder, embedModel string) error {
	if err := ingestNotifications(ctx, db, emb, embedModel); err != nil {
		log.Printf("rag ingest notifications: %v", err)
	}
	if err := ingestMessages(ctx, db, emb, embedModel); err != nil {
		log.Printf("rag ingest messages: %v", err)
	}
	if err := ingestIssues(ctx, db, emb, embedModel); err != nil {
		log.Printf("rag ingest issues: %v", err)
	}
	if err := ingestPullRequests(ctx, db, emb, embedModel); err != nil {
		log.Printf("rag ingest pull_requests: %v", err)
	}
	if err := ingestComments(ctx, db, emb, embedModel); err != nil {
		log.Printf("rag ingest comments: %v", err)
	}
	return nil
}

func ingestNotifications(ctx context.Context, db *sql.DB, emb Embedder, embedModel string) error {
	wm, err := getWatermark(db, "notifications")
	if err != nil {
		return err
	}
	wmStr := wm.Format(time.RFC3339Nano)
	rows, err := db.Query(`
		SELECT id, type, COALESCE(title,''), content, source, COALESCE(url,''), created_at
		FROM notifications
		WHERE created_at > ?
		ORDER BY created_at ASC
		LIMIT ?
	`, wmStr, ingestBatchRows)
	if err != nil {
		return err
	}
	defer rows.Close()

	var maxTS time.Time
	for rows.Next() {
		var id, typ, title, content, source, url, createdAt string
		if err := rows.Scan(&id, &typ, &title, &content, &source, &url, &createdAt); err != nil {
			return err
		}
		ts, _ := parseSQLiteTime(createdAt)
		if ts.After(maxTS) {
			maxTS = ts
		}
		body := fmt.Sprintf("[%s] %s\n%s\nSource: %s", typ, title, content, source)
		meta, _ := json.Marshal(map[string]string{"source_table": "notifications", "entity_id": id, "source": source, "url": url})
		if err := replaceEntityChunks(ctx, db, emb, embedModel, "notifications", id, string(meta), body); err != nil {
			return err
		}
	}
	if !maxTS.IsZero() {
		return setWatermark(db, "notifications", maxTS)
	}
	return nil
}

func ingestMessages(ctx context.Context, db *sql.DB, emb Embedder, embedModel string) error {
	wm, err := getWatermark(db, "messages")
	if err != nil {
		return err
	}
	wmStr := wm.Format(time.RFC3339Nano)
	rows, err := db.Query(`
		SELECT id, content, COALESCE(channel,''), COALESCE(source,''), COALESCE(type,''), created_at, COALESCE(updated_at, created_at)
		FROM messages
		WHERE COALESCE(updated_at, created_at) > ?
		ORDER BY COALESCE(updated_at, created_at) ASC
		LIMIT ?
	`, wmStr, ingestBatchRows)
	if err != nil {
		return err
	}
	defer rows.Close()

	var maxTS time.Time
	for rows.Next() {
		var id, content, channel, source, typ, createdAt, changedAt string
		if err := rows.Scan(&id, &content, &channel, &source, &typ, &createdAt, &changedAt); err != nil {
			return err
		}
		ts, _ := parseSQLiteTime(changedAt)
		if ts.After(maxTS) {
			maxTS = ts
		}
		body := fmt.Sprintf("Message in %s (%s): %s", channel, source, content)
		meta, _ := json.Marshal(map[string]string{"source_table": "messages", "entity_id": id, "source": source, "channel": channel, "type": typ})
		if err := replaceEntityChunks(ctx, db, emb, embedModel, "messages", id, string(meta), body); err != nil {
			return err
		}
	}
	if !maxTS.IsZero() {
		return setWatermark(db, "messages", maxTS)
	}
	return nil
}

func ingestIssues(ctx context.Context, db *sql.DB, emb Embedder, embedModel string) error {
	wm, err := getWatermark(db, "issues")
	if err != nil {
		return err
	}
	wmStr := wm.Format(time.RFC3339Nano)
	rows, err := db.Query(`
		SELECT id, title, COALESCE(description,''), status, source, COALESCE(url,''), created_at, COALESCE(updated_at, created_at)
		FROM issues
		WHERE COALESCE(updated_at, created_at) > ?
		ORDER BY COALESCE(updated_at, created_at) ASC
		LIMIT ?
	`, wmStr, ingestBatchRows)
	if err != nil {
		return err
	}
	defer rows.Close()

	var maxTS time.Time
	for rows.Next() {
		var id, title, desc, status, source, url, createdAt, changedAt string
		if err := rows.Scan(&id, &title, &desc, &status, &source, &url, &createdAt, &changedAt); err != nil {
			return err
		}
		ts, _ := parseSQLiteTime(changedAt)
		if ts.After(maxTS) {
			maxTS = ts
		}
		body := fmt.Sprintf("Issue [%s] %s\n%s\nURL: %s", status, title, desc, url)
		meta, _ := json.Marshal(map[string]string{"source_table": "issues", "entity_id": id, "source": source, "url": url, "title": title})
		if err := replaceEntityChunks(ctx, db, emb, embedModel, "issues", id, string(meta), body); err != nil {
			return err
		}
	}
	if !maxTS.IsZero() {
		return setWatermark(db, "issues", maxTS)
	}
	return nil
}

func ingestPullRequests(ctx context.Context, db *sql.DB, emb Embedder, embedModel string) error {
	wm, err := getWatermark(db, "pull_requests")
	if err != nil {
		return err
	}
	wmStr := wm.Format(time.RFC3339Nano)
	rows, err := db.Query(`
		SELECT id, title, COALESCE(description,''), status, source, source_branch, target_branch, COALESCE(url,''), created_at, COALESCE(updated_at, created_at)
		FROM pull_requests
		WHERE COALESCE(updated_at, created_at) > ?
		ORDER BY COALESCE(updated_at, created_at) ASC
		LIMIT ?
	`, wmStr, ingestBatchRows)
	if err != nil {
		return err
	}
	defer rows.Close()

	var maxTS time.Time
	for rows.Next() {
		var id, title, desc, status, source, sb, tb, url, createdAt, changedAt string
		if err := rows.Scan(&id, &title, &desc, &status, &source, &sb, &tb, &url, &createdAt, &changedAt); err != nil {
			return err
		}
		ts, _ := parseSQLiteTime(changedAt)
		if ts.After(maxTS) {
			maxTS = ts
		}
		body := fmt.Sprintf("Pull request [%s] %s\n%s → %s\n%s\nURL: %s", status, title, sb, tb, desc, url)
		meta, _ := json.Marshal(map[string]string{"source_table": "pull_requests", "entity_id": id, "source": source, "url": url, "title": title})
		if err := replaceEntityChunks(ctx, db, emb, embedModel, "pull_requests", id, string(meta), body); err != nil {
			return err
		}
	}
	if !maxTS.IsZero() {
		return setWatermark(db, "pull_requests", maxTS)
	}
	return nil
}

func ingestComments(ctx context.Context, db *sql.DB, emb Embedder, embedModel string) error {
	wm, err := getWatermark(db, "comments")
	if err != nil {
		return err
	}
	wmStr := wm.Format(time.RFC3339Nano)
	rows, err := db.Query(`
		SELECT id, content, parent_type, parent_id, COALESCE(file_path,''), created_at, COALESCE(updated_at, created_at)
		FROM comments
		WHERE COALESCE(updated_at, created_at) > ?
		ORDER BY COALESCE(updated_at, created_at) ASC
		LIMIT ?
	`, wmStr, ingestBatchRows)
	if err != nil {
		return err
	}
	defer rows.Close()

	var maxTS time.Time
	for rows.Next() {
		var id, content, parentType, parentID, filePath, createdAt, changedAt string
		if err := rows.Scan(&id, &content, &parentType, &parentID, &filePath, &createdAt, &changedAt); err != nil {
			return err
		}
		ts, _ := parseSQLiteTime(changedAt)
		if ts.After(maxTS) {
			maxTS = ts
		}
		body := fmt.Sprintf("Comment on %s %s%s\n%s", parentType, parentID, formatPath(filePath), content)
		meta, _ := json.Marshal(map[string]string{"source_table": "comments", "entity_id": id, "parent_type": parentType, "parent_id": parentID, "file_path": filePath})
		if err := replaceEntityChunks(ctx, db, emb, embedModel, "comments", id, string(meta), body); err != nil {
			return err
		}
	}
	if !maxTS.IsZero() {
		return setWatermark(db, "comments", maxTS)
	}
	return nil
}

func formatPath(fp string) string {
	if fp == "" {
		return "\n"
	}
	return fmt.Sprintf(" (%s)\n", fp)
}

func parseSQLiteTime(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, s)
}

func replaceEntityChunks(ctx context.Context, db *sql.DB, emb Embedder, embedModel, sourceTable, entityID, metadataJSON, fullText string) error {
	if err := deleteChunksForEntity(db, sourceTable, entityID); err != nil {
		return err
	}
	parts := SplitText(fullText)
	if len(parts) == 0 {
		return nil
	}
	vecs, err := emb.EmbedMany(ctx, parts)
	if err != nil || len(vecs) != len(parts) {
		vecs = nil
		for _, p := range parts {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			v, e := emb.Embed(ctx, p)
			if e != nil {
				return fmt.Errorf("embed chunk: %w", e)
			}
			vecs = append(vecs, v)
		}
	}
	for i, p := range parts {
		h := hashContent(p)
		var vec []float32
		if i < len(vecs) {
			vec = vecs[i]
		}
		if err := insertChunk(db, sourceTable, entityID, i, h, p, metadataJSON, embedModel, vec); err != nil {
			return err
		}
	}
	return nil
}
