package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
)

// AIRouter manages AI providers and routes requests to the appropriate provider
type AIRouter struct {
	cloudProvider      AIProvider
	localProvider      AIProvider
	enterpriseProvider AIProvider
	config             *Config
	mu                 sync.RWMutex
}

// NewAIRouter creates a new AI router
func NewAIRouter(config *Config) *AIRouter {
	if config == nil {
		config = &Config{
			Mode:        ModeLocal,
			PrivacyMode: true,
			LocalModel:  "llama3.2:3b",
		}
	}

	return &AIRouter{
		config: config,
	}
}

// SetProviders sets the AI providers
func (r *AIRouter) SetProviders(local, cloud, enterprise AIProvider) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.localProvider = local
	r.cloudProvider = cloud
	r.enterpriseProvider = enterprise
}

// SelectProvider selects the appropriate AI provider based on configuration
func (r *AIRouter) SelectProvider(ctx context.Context) (AIProvider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	switch r.config.Mode {
	case ModeLocal:
		if r.localProvider == nil {
			return nil, fmt.Errorf("local provider not configured")
		}
		return r.localProvider, nil

	case ModeCloud:
		if r.cloudProvider == nil {
			return nil, fmt.Errorf("cloud provider not configured")
		}
		return r.cloudProvider, nil

	case ModeEnterprise:
		if r.enterpriseProvider == nil {
			return nil, fmt.Errorf("enterprise provider not configured")
		}
		return r.enterpriseProvider, nil

	case ModeAuto:
		// For now, always use local
		// Later: check quota, health, etc.
		if r.localProvider == nil {
			return nil, fmt.Errorf("local provider not configured")
		}
		return r.localProvider, nil

	default:
		// Default to local
		if r.localProvider == nil {
			return nil, fmt.Errorf("local provider not configured")
		}
		return r.localProvider, nil
	}
}

// Complete routes a completion request to the appropriate provider
func (r *AIRouter) Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	provider, err := r.SelectProvider(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to select provider: %w", err)
	}

	// Set default model if not specified
	if req.Model == "" {
		req.Model = r.config.LocalModel
	}

	reqJSON, err := json.Marshal(req)
	if err != nil {
		reqJSON = []byte(`"(marshal failed)"`)
	}

	resp, err := provider.Complete(ctx, req)
	if err != nil {
		log.Printf("ai complete error: request=%s err=%v", string(reqJSON), err)
		return nil, err
	}

	respJSON, err := json.Marshal(resp)
	if err != nil {
		respJSON = []byte(`"(marshal failed)"`)
	}
	log.Printf("ai complete: request=%s response=%s", string(reqJSON), string(respJSON))

	return resp, nil
}

// StreamComplete routes a streaming completion request to the appropriate provider
func (r *AIRouter) StreamComplete(ctx context.Context, req *CompletionRequest) (<-chan *StreamChunk, error) {
	provider, err := r.SelectProvider(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to select provider: %w", err)
	}

	// Set default model if not specified
	if req.Model == "" {
		req.Model = r.config.LocalModel
	}

	return provider.StreamComplete(ctx, req)
}

// GetAvailableModels returns available models from all providers
func (r *AIRouter) GetAvailableModels(ctx context.Context) ([]Model, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var allModels []Model

	// Get models from local provider
	if r.localProvider != nil {
		localModels, err := r.localProvider.GetAvailableModels(ctx)
		if err == nil {
			allModels = append(allModels, localModels...)
		}
	}

	// Get models from cloud provider
	if r.cloudProvider != nil {
		cloudModels, err := r.cloudProvider.GetAvailableModels(ctx)
		if err == nil {
			allModels = append(allModels, cloudModels...)
		}
	}

	// Get models from enterprise provider
	if r.enterpriseProvider != nil {
		enterpriseModels, err := r.enterpriseProvider.GetAvailableModels(ctx)
		if err == nil {
			allModels = append(allModels, enterpriseModels...)
		}
	}

	return allModels, nil
}

// HealthCheck checks the health of all providers
func (r *AIRouter) HealthCheck(ctx context.Context) ProviderHealth {
	r.mu.RLock()
	defer r.mu.RUnlock()

	health := ProviderHealth{
		Local:      "unavailable",
		Cloud:      "unavailable",
		Enterprise: "unavailable",
	}

	// Check local provider
	if r.localProvider != nil {
		if err := r.localProvider.HealthCheck(ctx); err == nil {
			health.Local = "healthy"
		} else {
			health.Local = "unhealthy"
		}
	}

	// Check cloud provider
	if r.cloudProvider != nil {
		if err := r.cloudProvider.HealthCheck(ctx); err == nil {
			health.Cloud = "healthy"
		} else {
			health.Cloud = "unhealthy"
		}
	}

	// Check enterprise provider
	if r.enterpriseProvider != nil {
		if err := r.enterpriseProvider.HealthCheck(ctx); err == nil {
			health.Enterprise = "healthy"
		} else {
			health.Enterprise = "unhealthy"
		}
	}

	return health
}

// UpdateConfig updates the AI configuration
func (r *AIRouter) UpdateConfig(config *Config) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.config = config
}

// GetConfig returns the current AI configuration
func (r *AIRouter) GetConfig() *Config {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.config
}

// GetProviderStatus returns the status of all providers
func (r *AIRouter) GetProviderStatus(ctx context.Context) map[string]string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	status := make(map[string]string)

	// Check local provider
	if r.localProvider != nil {
		if err := r.localProvider.HealthCheck(ctx); err == nil {
			status["local"] = "healthy"
		} else {
			status["local"] = "unhealthy"
		}
	} else {
		status["local"] = "not_configured"
	}

	// Check cloud provider
	if r.cloudProvider != nil {
		if err := r.cloudProvider.HealthCheck(ctx); err == nil {
			status["cloud"] = "healthy"
		} else {
			status["cloud"] = "unhealthy"
		}
	} else {
		status["cloud"] = "not_configured"
	}

	// Check enterprise provider
	if r.enterpriseProvider != nil {
		if err := r.enterpriseProvider.HealthCheck(ctx); err == nil {
			status["enterprise"] = "healthy"
		} else {
			status["enterprise"] = "unhealthy"
		}
	} else {
		status["enterprise"] = "not_configured"
	}

	return status
}
