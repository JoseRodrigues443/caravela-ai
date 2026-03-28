package rag

import "time"

// EntityRef ties a suggestion to integration data for deep links.
type EntityRef struct {
	Table string `json:"table"`
	ID    string `json:"id"`
}

// RelatedLink is resolved at read time for the UI (not stored in ai_suggestions).
type RelatedLink struct {
	Label string `json:"label"`
	URL   string `json:"url,omitempty"`
	Kind  string `json:"kind,omitempty"` // pull_request, issue, message, ...
}

// Suggestion is a persisted AI insight (maps to ai_suggestions).
type Suggestion struct {
	ID                 string            `json:"id"`
	Title              string            `json:"title"`
	Summary            string            `json:"summary"`
	Severity           string            `json:"severity,omitempty"`
	Category           string            `json:"category,omitempty"`
	EvidenceChunkIDs   []int64           `json:"evidence_chunk_ids,omitempty"`
	EntityRefs         []EntityRef       `json:"entity_refs,omitempty"`
	RelatedLinks       []RelatedLink     `json:"related_links,omitempty"`
	State              string            `json:"state"`
	Tags               []string          `json:"tags,omitempty"`
	PinnedUntil        *time.Time        `json:"pinned_until,omitempty"`
	DedupKey           string            `json:"dedup_key,omitempty"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
}

// chunkRecord is an internal row joined with embedding for search.
type chunkRecord struct {
	ID           int64
	SourceTable  string
	EntityID     string
	ChunkIndex   int
	Body         string
	MetadataJSON string
	Embedding    []float32
	CreatedAt    time.Time
}
