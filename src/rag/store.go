package rag

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

func getWatermark(db *sql.DB, sourceTable string) (time.Time, error) {
	var ws sql.NullString
	err := db.QueryRow(`SELECT watermark_ts FROM rag_ingestion_cursors WHERE source_table = ?`, sourceTable).Scan(&ws)
	if err == sql.ErrNoRows || !ws.Valid {
		return time.Unix(0, 0).UTC(), nil
	}
	if err != nil {
		return time.Time{}, err
	}
	t, err := time.Parse(time.RFC3339Nano, ws.String)
	if err != nil {
		t, err = time.Parse(time.RFC3339, ws.String)
	}
	if err != nil {
		return time.Unix(0, 0).UTC(), nil
	}
	return t.UTC(), nil
}

func setWatermark(db *sql.DB, sourceTable string, t time.Time) error {
	s := t.UTC().Format(time.RFC3339Nano)
	_, err := db.Exec(`
		INSERT INTO rag_ingestion_cursors (source_table, watermark_ts)
		VALUES (?, ?)
		ON CONFLICT(source_table) DO UPDATE SET watermark_ts = excluded.watermark_ts
	`, sourceTable, s)
	return err
}

func deleteChunksForEntity(db *sql.DB, sourceTable, entityID string) error {
	_, err := db.Exec(`DELETE FROM rag_chunks WHERE source_table = ? AND entity_id = ?`, sourceTable, entityID)
	return err
}

func insertChunk(db *sql.DB, sourceTable, entityID string, chunkIndex int, contentHash, body, metadataJSON, embedModel string, embedding []float32) error {
	var embJSON []byte
	var err error
	if len(embedding) > 0 {
		embJSON, err = json.Marshal(embedding)
		if err != nil {
			return err
		}
	}
	_, err = db.Exec(`
		INSERT INTO rag_chunks (source_table, entity_id, chunk_index, content_hash, body, metadata, embedding_json, embed_model)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, sourceTable, entityID, chunkIndex, contentHash, body, metadataJSON, string(embJSON), embedModel)
	return err
}

func loadChunksWithEmbeddings(db *sql.DB, limit int) ([]chunkRecord, error) {
	if limit <= 0 {
		limit = 3000
	}
	rows, err := db.Query(`
		SELECT id, source_table, entity_id, chunk_index, body, metadata, embedding_json, created_at
		FROM rag_chunks
		WHERE embedding_json IS NOT NULL AND TRIM(embedding_json) != ''
		ORDER BY created_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []chunkRecord
	for rows.Next() {
		var cr chunkRecord
		var meta, emb sql.NullString
		var createdAt string
		if err := rows.Scan(&cr.ID, &cr.SourceTable, &cr.EntityID, &cr.ChunkIndex, &cr.Body, &meta, &emb, &createdAt); err != nil {
			return nil, err
		}
		if meta.Valid {
			cr.MetadataJSON = meta.String
		}
		if emb.Valid {
			var vec []float32
			if err := json.Unmarshal([]byte(emb.String), &vec); err != nil {
				continue
			}
			cr.Embedding = vec
		}
		if t, err := time.Parse(time.RFC3339Nano, createdAt); err == nil {
			cr.CreatedAt = t
		} else if t, err := time.Parse(time.RFC3339, createdAt); err == nil {
			cr.CreatedAt = t
		}
		list = append(list, cr)
	}
	return list, rows.Err()
}

func listActiveSuggestions(db *sql.DB, limit, offset int) ([]Suggestion, error) {
	if limit <= 0 {
		limit = 50
	}
	// Fetch extra rows so duplicate titles (legacy rows) still fill the page after deduplication.
	fetchN := limit*4 + offset + 32
	if fetchN > 400 {
		fetchN = 400
	}
	rows, err := db.Query(`
		SELECT id, title, summary, severity, category, evidence_chunk_ids, entity_refs, state, tags, pinned_until, dedup_key, created_at, updated_at
		FROM ai_suggestions
		WHERE state = 'active'
		ORDER BY updated_at DESC
		LIMIT ?
	`, fetchN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list, err := scanSuggestions(rows)
	if err != nil {
		return nil, err
	}
	list = dedupeSuggestionsByTitle(list)
	if offset >= len(list) {
		return []Suggestion{}, nil
	}
	end := offset + limit
	if end > len(list) {
		end = len(list)
	}
	list = list[offset:end]
	for i := range list {
		enrichSuggestionLinks(db, &list[i])
	}
	return list, nil
}

func getSuggestionByID(db *sql.DB, id string) (*Suggestion, error) {
	row := db.QueryRow(`
		SELECT id, title, summary, severity, category, evidence_chunk_ids, entity_refs, state, tags, pinned_until, dedup_key, created_at, updated_at
		FROM ai_suggestions WHERE id = ?
	`, id)
	var s Suggestion
	var sev, cat, ev, refs, tags, dedup sql.NullString
	var pinned sql.NullString
	var createdAt, updatedAt string
	err := row.Scan(&s.ID, &s.Title, &s.Summary, &sev, &cat, &ev, &refs, &s.State, &tags, &pinned, &dedup, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if sev.Valid {
		s.Severity = sev.String
	}
	if cat.Valid {
		s.Category = cat.String
	}
	if ev.Valid && ev.String != "" {
		_ = json.Unmarshal([]byte(ev.String), &s.EvidenceChunkIDs)
	}
	if refs.Valid && refs.String != "" {
		_ = json.Unmarshal([]byte(refs.String), &s.EntityRefs)
	}
	if tags.Valid && tags.String != "" {
		_ = json.Unmarshal([]byte(tags.String), &s.Tags)
	}
	if dedup.Valid {
		s.DedupKey = dedup.String
	}
	if pinned.Valid && pinned.String != "" {
		if t, err := time.Parse(time.RFC3339Nano, pinned.String); err == nil {
			s.PinnedUntil = &t
		} else if t, err := time.Parse(time.RFC3339, pinned.String); err == nil {
			s.PinnedUntil = &t
		}
	}
	s.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
	if s.CreatedAt.IsZero() {
		s.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	}
	s.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAt)
	if s.UpdatedAt.IsZero() {
		s.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	}
	return &s, nil
}

func scanSuggestions(rows *sql.Rows) ([]Suggestion, error) {
	var out []Suggestion
	for rows.Next() {
		var s Suggestion
		var sev, cat, ev, refs, tags, dedup sql.NullString
		var pinned sql.NullString
		var createdAt, updatedAt string
		if err := rows.Scan(&s.ID, &s.Title, &s.Summary, &sev, &cat, &ev, &refs, &s.State, &tags, &pinned, &dedup, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		if sev.Valid {
			s.Severity = sev.String
		}
		if cat.Valid {
			s.Category = cat.String
		}
		if ev.Valid && ev.String != "" {
			_ = json.Unmarshal([]byte(ev.String), &s.EvidenceChunkIDs)
		}
		if refs.Valid && refs.String != "" {
			_ = json.Unmarshal([]byte(refs.String), &s.EntityRefs)
		}
		if tags.Valid && tags.String != "" {
			_ = json.Unmarshal([]byte(tags.String), &s.Tags)
		}
		if dedup.Valid {
			s.DedupKey = dedup.String
		}
		if pinned.Valid && pinned.String != "" {
			if t, err := time.Parse(time.RFC3339Nano, pinned.String); err == nil {
				s.PinnedUntil = &t
			} else if t, err := time.Parse(time.RFC3339, pinned.String); err == nil {
				s.PinnedUntil = &t
			}
		}
		s.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
		if s.CreatedAt.IsZero() {
			s.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		}
		s.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAt)
		if s.UpdatedAt.IsZero() {
			s.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func persistSuggestion(db *sql.DB, s *Suggestion) error {
	ev, err := json.Marshal(s.EvidenceChunkIDs)
	if err != nil {
		return err
	}
	refs, err := json.Marshal(s.EntityRefs)
	if err != nil {
		return err
	}
	tagJSON, err := json.Marshal(s.Tags)
	if err != nil {
		return err
	}
	var pinned interface{}
	if s.PinnedUntil != nil {
		pinned = s.PinnedUntil.UTC().Format(time.RFC3339Nano)
	}
	now := time.Now().UTC()

	if s.DedupKey != "" {
		var existingID, existingState string
		var existingTags sql.NullString
		err := db.QueryRow(`SELECT id, state, tags FROM ai_suggestions WHERE dedup_key = ?`, s.DedupKey).Scan(&existingID, &existingState, &existingTags)
		if err == nil && existingID != "" {
			if existingState == "dismissed" {
				// User dismissed this insight; a later RAG run must not resurrect it.
				return nil
			}
			s.ID = existingID
			mergedTags := s.Tags
			if existingTags.Valid && existingTags.String != "" {
				var old []string
				_ = json.Unmarshal([]byte(existingTags.String), &old)
				mergedTags = append(stripOldServiceTags(old), s.Tags...)
			}
			tagJSON, err = json.Marshal(mergedTags)
			if err != nil {
				return err
			}
			_, err = db.Exec(`
				UPDATE ai_suggestions SET title=?, summary=?, severity=?, category=?, evidence_chunk_ids=?, entity_refs=?, state=?, tags=?, pinned_until=?, updated_at=?
				WHERE id = ?
			`, s.Title, s.Summary, nullStr(s.Severity), nullStr(s.Category), string(ev), string(refs), s.State, string(tagJSON), pinned, now.Format(time.RFC3339Nano), existingID)
			return err
		}
	}

	created := s.CreatedAt
	if created.IsZero() {
		created = now
	}
	_, err = db.Exec(`
		INSERT INTO ai_suggestions (id, title, summary, severity, category, evidence_chunk_ids, entity_refs, state, tags, pinned_until, dedup_key, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, s.ID, s.Title, s.Summary, nullStr(s.Severity), nullStr(s.Category), string(ev), string(refs), s.State, string(tagJSON), pinned, nullDedup(s.DedupKey), created.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
	return err
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func nullDedup(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func updateSuggestionPatch(db *sql.DB, id string, state *string, tags *[]string, pinnedUntil *time.Time) error {
	su, err := getSuggestionByID(db, id)
	if err != nil || su == nil {
		return fmt.Errorf("suggestion not found")
	}
	if state != nil {
		su.State = *state
	}
	if tags != nil {
		su.Tags = *tags
	}
	if pinnedUntil != nil {
		su.PinnedUntil = pinnedUntil
	}
	ev, _ := json.Marshal(su.EvidenceChunkIDs)
	refs, _ := json.Marshal(su.EntityRefs)
	tagsJ, _ := json.Marshal(su.Tags)
	var pinned interface{}
	if su.PinnedUntil != nil {
		pinned = su.PinnedUntil.UTC().Format(time.RFC3339Nano)
	}
	now := time.Now().UTC()
	_, err = db.Exec(`
		UPDATE ai_suggestions SET state = ?, tags = ?, pinned_until = ?, evidence_chunk_ids = ?, entity_refs = ?, updated_at = ?
		WHERE id = ?
	`, su.State, string(tagsJ), pinned, string(ev), string(refs), now.Format(time.RFC3339Nano), id)
	return err
}
