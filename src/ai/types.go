package ai

import (
	"context"
	"encoding/json"
	"time"
)

// AIProvider defines the interface for AI providers (Ollama, Cloud, Enterprise)
type AIProvider interface {
	Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error)
	StreamComplete(ctx context.Context, req *CompletionRequest) (<-chan *StreamChunk, error)
	GetAvailableModels(ctx context.Context) ([]Model, error)
	HealthCheck(ctx context.Context) error
}

// CompletionRequest represents a request for AI completion
type CompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"` // 0.3 for consistent actions
	MaxTokens   int       `json:"max_tokens,omitempty"`  // ~200 for action suggestions
	Stream      bool      `json:"stream,omitempty"`
	Format      string    `json:"format,omitempty"` // "json" for structured output
}

// Message represents a single message in a conversation
type Message struct {
	Role    string `json:"role"` // system, user, assistant
	Content string `json:"content"`
}

// CompletionResponse represents the response from an AI completion
type CompletionResponse struct {
	ID      string        `json:"id"`
	Model   string        `json:"model"`
	Content string        `json:"content"`
	Usage   TokenUsage    `json:"usage"`
	Latency time.Duration `json:"latency"`
}

// MarshalJSON custom JSON marshaling for CompletionResponse
func (c *CompletionResponse) MarshalJSON() ([]byte, error) {
	type Alias CompletionResponse
	return json.Marshal(&struct {
		Latency int64 `json:"latency"` // Duration in milliseconds
		*Alias
	}{
		Latency: int64(c.Latency / time.Millisecond),
		Alias:   (*Alias)(c),
	})
}

// TokenUsage tracks token consumption
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// StreamChunk represents a chunk of streaming response
type StreamChunk struct {
	Content string `json:"content"`
	Done    bool   `json:"done"`
}

// Model represents an AI model
type Model struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Size      int64  `json:"size"` // bytes
	Available bool   `json:"available"`
	Provider  string `json:"provider"`
}

// ProviderMode defines the AI provider mode
type ProviderMode string

const (
	ModeAuto       ProviderMode = "auto"
	ModeCloud      ProviderMode = "cloud" // Mock → local for now
	ModeLocal      ProviderMode = "local"
	ModeEnterprise ProviderMode = "enterprise"
)

// Config represents AI configuration
type Config struct {
	Mode            ProviderMode `json:"mode"`
	PrivacyMode     bool           `json:"privacyMode"`
	LocalModel      string         `json:"localModel"` // "llama3.2:3b"
	EmbeddingModel  string         `json:"embeddingModel,omitempty"` // e.g. "nomic-embed-text" for RAG
}

// Event represents an event that needs AI processing
type Event struct {
	Type        EventType              `json:"type"`
	Source      string                 `json:"source"` // "github", "slack", "gmail"
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Metadata    map[string]interface{} `json:"metadata"`
	ReceivedAt  time.Time              `json:"received_at"`
}

// EventType defines the type of event
type EventType string

const (
	EventTypeMergeRequest EventType = "merge_request"
	EventTypeSlackMessage EventType = "slack_message"
	EventTypeCalendar     EventType = "calendar"
	EventTypeEmail        EventType = "email"
)

// ActionSuggestion represents an AI-generated action suggestion
type ActionSuggestion struct {
	Action     string  `json:"action"`                // "review", "approve", "reply", etc.
	Confidence float64 `json:"confidence"`            // 0.0 - 1.0
	Reasoning  string  `json:"reasoning"`             // Why this action
	Priority   string  `json:"priority"`              // "high", "medium", "low"
	DraftReply string  `json:"draft_reply,omitempty"` // For reply actions
}

// ProviderHealth represents the health status of AI providers
type ProviderHealth struct {
	Local      string `json:"local"`
	Cloud      string `json:"cloud"`
	Enterprise string `json:"enterprise"`
}
