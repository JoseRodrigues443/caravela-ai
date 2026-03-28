package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"caravela-ai/src/ai"
)

// OllamaProvider implements AIProvider interface for Ollama
type OllamaProvider struct {
	baseURL      string
	httpClient   *http.Client
	defaultModel string
}

// OllamaCompletionRequest represents the request format for Ollama API
type OllamaCompletionRequest struct {
	Model       string       `json:"model"`
	Messages    []ai.Message `json:"messages"`
	Temperature float64      `json:"temperature,omitempty"`
	MaxTokens   int          `json:"max_tokens,omitempty"`
	Stream      bool         `json:"stream,omitempty"`
	Format      string       `json:"format,omitempty"`
}

// OllamaCompletionResponse represents the response format from Ollama API
type OllamaCompletionResponse struct {
	Model   string `json:"model"`
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// OllamaModel represents a model from Ollama
type OllamaModel struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Modified string `json:"modified_at"`
}

// OllamaModelsResponse represents the response from Ollama models endpoint
type OllamaModelsResponse struct {
	Models []OllamaModel `json:"models"`
}

// NewOllamaProvider creates a new Ollama provider
func NewOllamaProvider(baseURL, defaultModel string) *OllamaProvider {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if defaultModel == "" {
		defaultModel = "llama3.2:3b"
	}

	return &OllamaProvider{
		baseURL:      baseURL,
		defaultModel: defaultModel,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Complete sends a completion request to Ollama
func (o *OllamaProvider) Complete(ctx context.Context, req *ai.CompletionRequest) (*ai.CompletionResponse, error) {
	start := time.Now()

	// Use default model if not specified
	model := req.Model
	if model == "" {
		model = o.defaultModel
	}

	// Convert to Ollama format
	ollamaReq := OllamaCompletionRequest{
		Model:       model,
		Messages:    req.Messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      false,
		Format:      req.Format,
	}

	// Marshal request
	reqBody, err := json.Marshal(ollamaReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/api/chat", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama API error %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var ollamaResp OllamaCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	latency := time.Since(start)

	// Convert to our format
	return &ai.CompletionResponse{
		ID:      fmt.Sprintf("ollama-%d", time.Now().UnixNano()),
		Model:   ollamaResp.Model,
		Content: ollamaResp.Message.Content,
		Usage: ai.TokenUsage{
			PromptTokens:     ollamaResp.Usage.PromptTokens,
			CompletionTokens: ollamaResp.Usage.CompletionTokens,
			TotalTokens:      ollamaResp.Usage.TotalTokens,
		},
		Latency: latency,
	}, nil
}

// StreamComplete sends a streaming completion request to Ollama
func (o *OllamaProvider) StreamComplete(ctx context.Context, req *ai.CompletionRequest) (<-chan *ai.StreamChunk, error) {
	ch := make(chan *ai.StreamChunk, 100)

	go func() {
		defer close(ch)

		// Use default model if not specified
		model := req.Model
		if model == "" {
			model = o.defaultModel
		}

		// Convert to Ollama format
		ollamaReq := OllamaCompletionRequest{
			Model:       model,
			Messages:    req.Messages,
			Temperature: req.Temperature,
			MaxTokens:   req.MaxTokens,
			Stream:      true,
			Format:      req.Format,
		}

		// Marshal request
		reqBody, err := json.Marshal(ollamaReq)
		if err != nil {
			ch <- &ai.StreamChunk{Content: "", Done: true}
			return
		}

		// Create HTTP request
		httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/api/chat", bytes.NewBuffer(reqBody))
		if err != nil {
			ch <- &ai.StreamChunk{Content: "", Done: true}
			return
		}

		httpReq.Header.Set("Content-Type", "application/json")

		// Send request
		resp, err := o.httpClient.Do(httpReq)
		if err != nil {
			ch <- &ai.StreamChunk{Content: "", Done: true}
			return
		}
		defer resp.Body.Close()

		// Check status code
		if resp.StatusCode != http.StatusOK {
			ch <- &ai.StreamChunk{Content: "", Done: true}
			return
		}

		// Stream response
		decoder := json.NewDecoder(resp.Body)
		for {
			var chunk struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
				Done bool `json:"done"`
			}

			if err := decoder.Decode(&chunk); err != nil {
				if err == io.EOF {
					break
				}
				continue
			}

			ch <- &ai.StreamChunk{
				Content: chunk.Message.Content,
				Done:    chunk.Done,
			}

			if chunk.Done {
				break
			}
		}
	}()

	return ch, nil
}

// GetAvailableModels returns available models from Ollama
func (o *OllamaProvider) GetAvailableModels(ctx context.Context) ([]ai.Model, error) {
	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "GET", o.baseURL+"/api/tags", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Send request
	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama API error %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var ollamaResp OllamaModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to our format
	models := make([]ai.Model, len(ollamaResp.Models))
	for i, model := range ollamaResp.Models {
		models[i] = ai.Model{
			ID:        model.Name,
			Name:      model.Name,
			Size:      model.Size,
			Available: true,
			Provider:  "ollama",
		}
	}

	return models, nil
}

// HealthCheck checks if Ollama is running and accessible
func (o *OllamaProvider) HealthCheck(ctx context.Context) error {
	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "GET", o.baseURL+"/api/tags", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Send request
	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("ollama not accessible: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama health check failed with status %d", resp.StatusCode)
	}

	return nil
}

// EnsureModelExists checks if a model is available and pulls it if not
func (o *OllamaProvider) EnsureModelExists(ctx context.Context, model string) error {
	// Get available models
	models, err := o.GetAvailableModels(ctx)
	if err != nil {
		return fmt.Errorf("failed to get available models: %w", err)
	}

	// Check if model exists
	for _, m := range models {
		if m.ID == model {
			return nil // Model exists
		}
	}

	// Model doesn't exist, pull it
	return o.PullModel(ctx, model)
}

// OllamaEmbedRequest is the request body for POST /api/embed.
type OllamaEmbedRequest struct {
	Model  string `json:"model"`
	Input  any    `json:"input"` // string or []string
	Prompt string `json:"prompt,omitempty"`
}

// OllamaEmbedResponse is the response from POST /api/embed (single input).
type OllamaEmbedResponse struct {
	Embedding []float64 `json:"embedding"`
}

// Embed returns a single embedding vector for the given text using Ollama's /api/embed.
func (o *OllamaProvider) Embed(ctx context.Context, model, input string) ([]float32, error) {
	if model == "" {
		model = o.defaultModel
	}
	reqBody, err := json.Marshal(OllamaEmbedRequest{Model: model, Input: input})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal embed request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/api/embed", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create embed request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("embed request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama embed error %d: %s", resp.StatusCode, string(body))
	}
	var out OllamaEmbedResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("failed to decode embed response: %w", err)
	}
	vec := make([]float32, len(out.Embedding))
	for i, v := range out.Embedding {
		vec[i] = float32(v)
	}
	return vec, nil
}

// EmbedMany embeds multiple strings in one request when Ollama accepts an array input.
func (o *OllamaProvider) EmbedMany(ctx context.Context, model string, inputs []string) ([][]float32, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	if model == "" {
		model = o.defaultModel
	}
	reqBody, err := json.Marshal(OllamaEmbedRequest{Model: model, Input: inputs})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal embed request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/api/embed", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create embed request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("embed request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama embed error %d: %s", resp.StatusCode, string(body))
	}
	var multi struct {
		Embeddings [][]float64 `json:"embeddings"`
	}
	if err := json.Unmarshal(body, &multi); err == nil && len(multi.Embeddings) > 0 {
		out := make([][]float32, len(multi.Embeddings))
		for i, e := range multi.Embeddings {
			out[i] = make([]float32, len(e))
			for j, v := range e {
				out[i][j] = float32(v)
			}
		}
		return out, nil
	}
	var single OllamaEmbedResponse
	if err := json.Unmarshal(body, &single); err != nil {
		return nil, fmt.Errorf("failed to decode embed response: %w", err)
	}
	vec := make([]float32, len(single.Embedding))
	for i, v := range single.Embedding {
		vec[i] = float32(v)
	}
	return [][]float32{vec}, nil
}

// PullModel downloads a model from Ollama
func (o *OllamaProvider) PullModel(ctx context.Context, model string) error {
	// Create pull request
	pullReq := map[string]string{
		"name": model,
	}

	reqBody, err := json.Marshal(pullReq)
	if err != nil {
		return fmt.Errorf("failed to marshal pull request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/api/pull", bytes.NewBuffer(reqBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to send pull request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ollama pull error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
