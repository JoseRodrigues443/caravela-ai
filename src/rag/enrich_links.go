package rag

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

const maxRelatedLinksPerSuggestion = 12

// enrichSuggestionLinks fills RelatedLinks from entity_refs and evidence chunks (DB + URLs).
func enrichSuggestionLinks(db *sql.DB, s *Suggestion) {
	if db == nil || s == nil {
		return
	}
	seen := make(map[string]struct{})
	var out []RelatedLink

	add := func(key, label, url, kind string) {
		label = strings.TrimSpace(label)
		if label == "" || key == "" {
			return
		}
		if _, ok := seen[key]; ok {
			return
		}
		if len(out) >= maxRelatedLinksPerSuggestion {
			return
		}
		seen[key] = struct{}{}
		out = append(out, RelatedLink{Label: label, URL: strings.TrimSpace(url), Kind: kind})
	}

	for _, ref := range s.EntityRefs {
		switch ref.Table {
		case "pull_requests":
			if lk := lookupPullRequestLink(db, ref.ID); lk != nil {
				add("pr:"+ref.ID, lk.Label, lk.URL, "pull_request")
			}
		case "issues":
			if lk := lookupIssueLink(db, ref.ID); lk != nil {
				add("issue:"+ref.ID, lk.Label, lk.URL, "issue")
			}
		case "messages":
			if lk := lookupMessageLink(db, ref.ID); lk != nil {
				add("msg:"+ref.ID, lk.Label, lk.URL, "message")
			}
		}
	}

	for _, chunkID := range s.EvidenceChunkIDs {
		if len(out) >= maxRelatedLinksPerSuggestion {
			break
		}
		meta := chunkMetadataByID(db, chunkID)
		if meta == nil {
			continue
		}
		tbl := meta["source_table"]
		eid := meta["entity_id"]
		url := meta["url"]
		if eid == "" {
			continue
		}
		switch tbl {
		case "pull_requests":
			key := "pr:" + eid
			if _, ok := seen[key]; ok {
				continue
			}
			if lk := lookupPullRequestLink(db, eid); lk != nil {
				add(key, lk.Label, lk.URL, "pull_request")
			} else if url != "" {
				add(key, shortTitle(meta, "Pull request"), url, "pull_request")
			}
		case "issues":
			key := "issue:" + eid
			if _, ok := seen[key]; ok {
				continue
			}
			if lk := lookupIssueLink(db, eid); lk != nil {
				add(key, lk.Label, lk.URL, "issue")
			} else if url != "" {
				add(key, shortTitle(meta, "Issue"), url, "issue")
			}
		}
	}

	s.RelatedLinks = out
}

func chunkMetadataByID(db *sql.DB, chunkID int64) map[string]string {
	var meta sql.NullString
	err := db.QueryRow(`SELECT metadata FROM rag_chunks WHERE id = ?`, chunkID).Scan(&meta)
	if err != nil || !meta.Valid || strings.TrimSpace(meta.String) == "" {
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(meta.String), &m); err != nil {
		return nil
	}
	return m
}

func shortTitle(meta map[string]string, fallback string) string {
	if t := strings.TrimSpace(meta["title"]); t != "" {
		return truncateRunes(t, 56)
	}
	return fallback
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 3 {
		return string(r[:max])
	}
	return string(r[:max-3]) + "..."
}

func lookupPullRequestLink(db *sql.DB, id string) *RelatedLink {
	var title, url, source sql.NullString
	var metaJSON sql.NullString
	err := db.QueryRow(`
		SELECT title, COALESCE(url,''), source, COALESCE(metadata,'')
		FROM pull_requests WHERE id = ?
	`, id).Scan(&title, &url, &source, &metaJSON)
	if err != nil {
		return nil
	}
	meta := map[string]string{}
	if metaJSON.Valid && metaJSON.String != "" {
		_ = json.Unmarshal([]byte(metaJSON.String), &meta)
	}
	label := formatPRLabel(source.String, meta, title.String)
	return &RelatedLink{Label: label, URL: url.String, Kind: "pull_request"}
}

func lookupIssueLink(db *sql.DB, id string) *RelatedLink {
	var title, url, source sql.NullString
	var metaJSON sql.NullString
	err := db.QueryRow(`
		SELECT title, COALESCE(url,''), source, COALESCE(metadata,'')
		FROM issues WHERE id = ?
	`, id).Scan(&title, &url, &source, &metaJSON)
	if err != nil {
		return nil
	}
	meta := map[string]string{}
	if metaJSON.Valid && metaJSON.String != "" {
		_ = json.Unmarshal([]byte(metaJSON.String), &meta)
	}
	label := formatIssueLabel(source.String, meta, title.String)
	return &RelatedLink{Label: label, URL: url.String, Kind: "issue"}
}

func lookupMessageLink(db *sql.DB, id string) *RelatedLink {
	var channel, source sql.NullString
	err := db.QueryRow(`
		SELECT COALESCE(channel,''), COALESCE(source,'')
		FROM messages WHERE id = ?
	`, id).Scan(&channel, &source)
	if err != nil {
		return nil
	}
	src := formatServiceLabel(source.String)
	label := src + " message"
	if channel.Valid && strings.TrimSpace(channel.String) != "" {
		label = fmt.Sprintf("%s · %s", src, strings.TrimSpace(channel.String))
	}
	return &RelatedLink{Label: label, Kind: "message"}
}

func formatPRLabel(source string, meta map[string]string, title string) string {
	num := strings.TrimSpace(meta["number"])
	if num == "" {
		num = strings.TrimSpace(meta["iid"])
	}
	src := strings.ToLower(strings.TrimSpace(source))
	switch src {
	case "github":
		if num != "" {
			return "GitHub PR #" + num
		}
	case "gitlab":
		if num != "" {
			return "GitLab MR !" + num
		}
	default:
		if num != "" {
			return fmt.Sprintf("%s #%s", formatServiceLabel(source), num)
		}
	}
	t := strings.TrimSpace(title)
	if t != "" {
		return truncateRunes(t, 56)
	}
	return "Pull request"
}

func formatIssueLabel(source string, meta map[string]string, title string) string {
	num := strings.TrimSpace(meta["number"])
	if num == "" {
		num = strings.TrimSpace(meta["iid"])
	}
	src := strings.ToLower(strings.TrimSpace(source))
	if num != "" {
		switch src {
		case "github":
			return "GitHub issue #" + num
		case "gitlab":
			return "GitLab issue !" + num
		default:
			return fmt.Sprintf("%s #%s", formatServiceLabel(source), num)
		}
	}
	t := strings.TrimSpace(title)
	if t != "" {
		return truncateRunes(t, 56)
	}
	return "Issue"
}
