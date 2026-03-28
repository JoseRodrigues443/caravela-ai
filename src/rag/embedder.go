package rag

import "context"

// Embedder generates vector embeddings for RAG (e.g. Ollama /api/embed).
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
	EmbedMany(ctx context.Context, texts []string) ([][]float32, error)
}
