package rag

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"
)

// Service runs RAG ingestion and background analysis.
type Service struct {
	DB            *sql.DB
	Embedder      Embedder
	EmbedModel    string
	Chat          Chat
	ChatModelName string
	// AllowAI returns whether AI features are enabled (optional; if nil, analysis always runs).
	AllowAI func() bool

	mu sync.Mutex

	fetchDebounceMu sync.Mutex
	afterFetchTimer *time.Timer
	// AfterFetchDebounce coalesces multiple rapid successful fetches (default 3s).
	AfterFetchDebounce time.Duration
}

// NewService constructs a RAG service. embedModel is the Ollama embedding model name (e.g. nomic-embed-text).
func NewService(db *sql.DB, emb Embedder, chat Chat, embedModel, chatModel string) *Service {
	if embedModel == "" {
		embedModel = "nomic-embed-text"
	}
	if chatModel == "" {
		chatModel = "llama3.2:3b"
	}
	return &Service{
		DB:            db,
		Embedder:      emb,
		EmbedModel:    embedModel,
		Chat:          chat,
		ChatModelName: chatModel,
	}
}

// RunPipeline ingests new rows and generates suggestions (serialized).
func (s *Service) RunPipeline(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.AllowAI != nil && !s.AllowAI() {
		return nil
	}
	if s.DB == nil || s.Embedder == nil || s.Chat == nil {
		return nil
	}
	runCtx, cancel := context.WithTimeout(ctx, 8*time.Minute)
	defer cancel()

	if err := runAnalysis(runCtx, s.DB, s.Embedder, s.EmbedModel, s.Chat, s.ChatModelName); err != nil {
		log.Printf("rag pipeline: %v", err)
		return err
	}
	return nil
}

// Slight delay after fetch so SQLite writers finish before RAG reads/writes.
const defaultAfterFetchDebounce = 5 * time.Second

// ScheduleAfterFetch queues a debounced RunPipeline after integration data was synced.
// Multiple fetches in a short window collapse to a single analysis run.
func (s *Service) ScheduleAfterFetch() {
	if s == nil {
		return
	}
	d := s.AfterFetchDebounce
	if d <= 0 {
		d = defaultAfterFetchDebounce
	}
	s.fetchDebounceMu.Lock()
	defer s.fetchDebounceMu.Unlock()
	if s.afterFetchTimer != nil {
		s.afterFetchTimer.Stop()
	}
	s.afterFetchTimer = time.AfterFunc(d, func() {
		runCtx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
		defer cancel()
		if err := s.RunPipeline(runCtx); err != nil {
			log.Printf("rag pipeline (after fetch): %v", err)
		}
	})
}

// ListActive returns paginated active suggestions.
func (s *Service) ListActive(limit, offset int) ([]Suggestion, error) {
	if s.DB == nil {
		return nil, nil
	}
	return listActiveSuggestions(s.DB, limit, offset)
}

// Patch updates state, tags, or pinned_until.
func (s *Service) Patch(id string, state *string, tags *[]string, pinnedUntil *time.Time) error {
	if s.DB == nil {
		return nil
	}
	return updateSuggestionPatch(s.DB, id, state, tags, pinnedUntil)
}

// StartBackground runs RunPipeline on a ticker (and once shortly after start).
func (s *Service) StartBackground(ctx context.Context, interval time.Duration) {
	if interval < time.Minute {
		interval = 10 * time.Minute
	}
	go func() {
		time.Sleep(15 * time.Second)
		_ = s.RunPipeline(context.Background())
	}()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = s.RunPipeline(context.Background())
		}
	}
}
