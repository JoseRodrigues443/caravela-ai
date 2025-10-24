package providers

import (
	"context"
	"fmt"
	"time"

	"caravela-ai/src/ai"
)

// CloudProvider implements AIProvider interface for cloud AI services
// Currently mocked and delegates to local Ollama provider
type CloudProvider struct {
	fallbackLocal ai.AIProvider
	mockMode      bool
	baseURL       string
	apiKey        string
}

// NewCloudProvider creates a new cloud provider
func NewCloudProvider(fallbackLocal ai.AIProvider, baseURL, apiKey string) *CloudProvider {
	return &CloudProvider{
		fallbackLocal: fallbackLocal,
		mockMode:      true, // Currently mocked
		baseURL:       baseURL,
		apiKey:        apiKey,
	}
}

// Complete sends a completion request to cloud AI service
// Currently delegates to local provider
func (c *CloudProvider) Complete(ctx context.Context, req *ai.CompletionRequest) (*ai.CompletionResponse, error) {
	if c.mockMode {
		// For now, just wrap calls to local provider
		// Add token tracking logic (mock increments)
		// Add latency simulation (optional)

		// Simulate some cloud processing delay
		time.Sleep(100 * time.Millisecond)

		// Delegate to local provider
		resp, err := c.fallbackLocal.Complete(ctx, req)
		if err != nil {
			return nil, err
		}

		// Mock cloud-specific response modifications
		resp.ID = fmt.Sprintf("cloud-%d", time.Now().UnixNano())
		resp.Model = "cloud-" + resp.Model

		// Mock token usage tracking (increment for cloud billing)
		resp.Usage.PromptTokens += 10
		resp.Usage.CompletionTokens += 5
		resp.Usage.TotalTokens += 15

		return resp, nil
	}

	// TODO: When implementing real cloud API:
	// 1. Check token quota
	// 2. Make actual API call to your backend
	// 3. Record usage

	return nil, fmt.Errorf("real cloud provider not implemented yet")
}

// StreamComplete sends a streaming completion request to cloud AI service
func (c *CloudProvider) StreamComplete(ctx context.Context, req *ai.CompletionRequest) (<-chan *ai.StreamChunk, error) {
	if c.mockMode {
		// Delegate to local provider for now
		return c.fallbackLocal.StreamComplete(ctx, req)
	}

	// TODO: Implement real cloud streaming
	return nil, fmt.Errorf("real cloud streaming not implemented yet")
}

// GetAvailableModels returns available models from cloud service
func (c *CloudProvider) GetAvailableModels(ctx context.Context) ([]ai.Model, error) {
	if c.mockMode {
		// Return mock cloud models
		return []ai.Model{
			{
				ID:        "gpt-4o-mini",
				Name:      "GPT-4o Mini",
				Size:      0, // Cloud models don't have local size
				Available: true,
				Provider:  "cloud",
			},
			{
				ID:        "gpt-3.5-turbo",
				Name:      "GPT-3.5 Turbo",
				Size:      0,
				Available: true,
				Provider:  "cloud",
			},
			{
				ID:        "claude-3-haiku",
				Name:      "Claude 3 Haiku",
				Size:      0,
				Available: true,
				Provider:  "cloud",
			},
		}, nil
	}

	// TODO: Implement real cloud model listing
	return nil, fmt.Errorf("real cloud model listing not implemented yet")
}

// HealthCheck checks if cloud service is accessible
func (c *CloudProvider) HealthCheck(ctx context.Context) error {
	if c.mockMode {
		// Mock health check - always healthy
		return nil
	}

	// TODO: Implement real cloud health check
	return fmt.Errorf("real cloud health check not implemented yet")
}

// SetMockMode sets whether the provider is in mock mode
func (c *CloudProvider) SetMockMode(mock bool) {
	c.mockMode = mock
}

// IsMockMode returns whether the provider is in mock mode
func (c *CloudProvider) IsMockMode() bool {
	return c.mockMode
}
