package rag

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"caravela-ai/src/ai"
)

// RAGChatResult is the response from interactive RAG Q&A over embedded chunks.
type RAGChatResult struct {
	Answer           string  `json:"answer"`
	EvidenceChunkIDs []int64 `json:"evidence_chunk_ids,omitempty"`
}

// ChatAnswer retrieves top-matching chunks for the question and completes an answer with the chat model.
func (s *Service) ChatAnswer(ctx context.Context, question string) (*RAGChatResult, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return nil, fmt.Errorf("empty question")
	}
	if s.AllowAI != nil && !s.AllowAI() {
		return nil, fmt.Errorf("AI features are disabled")
	}
	if s.DB == nil || s.Embedder == nil || s.Chat == nil {
		return nil, fmt.Errorf("RAG service not configured")
	}

	qvec, err := s.Embedder.Embed(ctx, question)
	if err != nil {
		return nil, fmt.Errorf("query embed: %w", err)
	}

	chunks, err := loadChunksWithEmbeddings(s.DB, 4000)
	if err != nil {
		return nil, err
	}
	if len(chunks) == 0 {
		return &RAGChatResult{
			Answer: "There is no indexed integration data yet. Sync at least one integration and wait for embeddings to build. Ensure Ollama is running with your embedding model (e.g. nomic-embed-text).",
		}, nil
	}

	type scored struct {
		cr    chunkRecord
		score float64
	}
	scores := make([]scored, 0, len(chunks))
	var skippedDimMismatch int
	for _, c := range chunks {
		if len(c.Embedding) == 0 {
			continue
		}
		if len(qvec) != len(c.Embedding) {
			skippedDimMismatch++
			continue
		}
		s, ok := ScoreRAG(qvec, c.Embedding)
		if !ok {
			continue
		}
		scores = append(scores, scored{c, s})
	}
	if len(scores) == 0 && skippedDimMismatch > 0 {
		return &RAGChatResult{
			Answer: fmt.Sprintf(
				"Stored embeddings use a different vector size than your current embedding model (query vectors have %d dimensions). "+
					"Set the same embedding model in AI settings as used for ingestion, or re-sync integrations so RAG chunks are re-embedded.",
				len(qvec),
			),
		}, nil
	}
	if len(scores) == 0 {
		return &RAGChatResult{
			Answer: "No chunks could be ranked for this question (embeddings missing or invalid). Sync integrations and wait for RAG ingestion to finish.",
		}, nil
	}
	sort.Slice(scores, func(i, j int) bool { return scores[i].score > scores[j].score })
	topN := 20
	if len(scores) < topN {
		topN = len(scores)
	}
	var ctxBuilder strings.Builder
	evidenceIDs := make([]int64, 0, topN)
	for i := 0; i < topN; i++ {
		c := scores[i].cr
		evidenceIDs = append(evidenceIDs, c.ID)
		ctxBuilder.WriteString(fmt.Sprintf("--- chunk id=%d table=%s entity=%s score=%.4f\n%s\n",
			c.ID, c.SourceTable, c.EntityID, scores[i].score, c.Body))
	}

	system := `You are a helpful engineering assistant. Answer the user's question using primarily the provided context chunks from their integrations (pull requests, issues, messages, notifications, etc.).
If the context does not contain enough information to answer, say so clearly. Be concise. When relevant, mention specific titles, numbers, or identifiers from the context. Do not invent facts not supported by the context.`

	user := "Context chunks:\n" + ctxBuilder.String() + "\n\nUser question:\n" + question

	req := &ai.CompletionRequest{
		Model:       s.ChatModelName,
		Messages:    []ai.Message{{Role: "system", Content: system}, {Role: "user", Content: user}},
		Temperature: 0.4,
		MaxTokens:   2000,
	}

	resp, err := s.Chat.Complete(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("chat completion: %w", err)
	}
	answer := strings.TrimSpace(resp.Content)
	if answer == "" {
		answer = "The model returned an empty response. Check that Ollama is running with your chat model."
	}
	return &RAGChatResult{Answer: answer, EvidenceChunkIDs: evidenceIDs}, nil
}
