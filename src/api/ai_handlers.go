package api

import (
	"caravela-ai/src/ai"
	"caravela-ai/src/ai/providers"
	"caravela-ai/src/ai/services"
	"caravela-ai/src/core/database"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// AIHandler handles AI-related API endpoints
type AIHandler struct {
	eventProcessor *services.EventProcessor
	aiRouter       *ai.AIRouter
	ollamaLocal    *providers.OllamaProvider
	dataStore      database.DataStore
}

// NewAIHandler creates a new AI handler
func NewAIHandler(dataStore database.DataStore) *AIHandler {
	// Create AI configuration
	config := &ai.Config{
		Mode:        ai.ModeLocal,
		PrivacyMode: true,
		LocalModel:  "llama3.2:3b",
	}

	// Create AI router
	aiRouter := ai.NewAIRouter(config)

	// Create providers
	ollamaProvider := providers.NewOllamaProvider("", "")
	cloudProvider := providers.NewCloudProvider(ollamaProvider, "", "")

	// Set providers in router
	aiRouter.SetProviders(ollamaProvider, cloudProvider, nil)

	// Create event processor
	eventProcessor := services.NewEventProcessor(aiRouter)

	return &AIHandler{
		eventProcessor: eventProcessor,
		aiRouter:       aiRouter,
		ollamaLocal:    ollamaProvider,
		dataStore:      dataStore,
	}
}

func (h *AIHandler) embeddingModel() string {
	c := h.aiRouter.GetConfig()
	if c != nil && c.EmbeddingModel != "" {
		return c.EmbeddingModel
	}
	return "nomic-embed-text"
}

// Embed returns an embedding vector for RAG (Ollama /api/embed).
func (h *AIHandler) Embed(ctx context.Context, text string) ([]float32, error) {
	if h.ollamaLocal == nil {
		return nil, fmt.Errorf("ollama provider not configured")
	}
	return h.ollamaLocal.Embed(ctx, h.embeddingModel(), text)
}

// EmbedMany embeds multiple texts in one call when supported by Ollama.
func (h *AIHandler) EmbedMany(ctx context.Context, texts []string) ([][]float32, error) {
	if h.ollamaLocal == nil {
		return nil, fmt.Errorf("ollama provider not configured")
	}
	return h.ollamaLocal.EmbedMany(ctx, h.embeddingModel(), texts)
}

// checkAIEnabled checks if AI features are enabled
func (h *AIHandler) checkAIEnabled(w http.ResponseWriter, r *http.Request) bool {
	settings, err := h.dataStore.GetAISettings()
	if err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to check AI settings: %v", err))
		return false
	}

	if !settings.AllowAI {
		respondError(w, http.StatusForbidden, "AI features are disabled. Please enable AI in settings to use this feature.")
		return false
	}

	return true
}

// SuggestActions handles POST /api/v1/ai/suggest-actions
// @Summary Get AI action suggestions for an event
// @Description Analyze an event and return AI-generated action suggestions
// @Tags AI
// @Accept json
// @Produce json
// @Param event body ai.Event true "Event to analyze"
// @Success 200 {object} ActionSuggestionsResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ai/suggest-actions [post]
func (h *AIHandler) SuggestActions(w http.ResponseWriter, r *http.Request) {
	// Check if AI is enabled
	if !h.checkAIEnabled(w, r) {
		return
	}

	var event ai.Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate event
	if event.Type == "" {
		respondError(w, http.StatusBadRequest, "Event type is required")
		return
	}

	// Set default values
	if event.ReceivedAt.IsZero() {
		event.ReceivedAt = time.Now()
	}
	if event.Metadata == nil {
		event.Metadata = make(map[string]interface{})
	}

	// Process event
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	suggestions, err := h.eventProcessor.SuggestActions(ctx, &event)
	if err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get suggestions: %v", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"suggestions": suggestions,
		"event_id":    string(event.Type) + "_" + fmt.Sprintf("%d", time.Now().Unix()),
		"timestamp":   time.Now().Format(time.RFC3339),
	})
}

// Complete handles POST /api/v1/ai/complete
// @Summary Complete an AI request
// @Description Send a completion request to the AI provider
// @Tags AI
// @Accept json
// @Produce json
// @Param request body ai.CompletionRequest true "Completion request"
// @Success 200 {object} CompletionResponseSwagger
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ai/complete [post]
func (h *AIHandler) Complete(w http.ResponseWriter, r *http.Request) {
	// Check if AI is enabled
	if !h.checkAIEnabled(w, r) {
		return
	}

	var req ai.CompletionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if len(req.Messages) == 0 {
		respondError(w, http.StatusBadRequest, "Messages are required")
		return
	}

	// Set defaults
	if req.Model == "" {
		req.Model = h.aiRouter.GetConfig().LocalModel
	}
	if req.Temperature == 0 {
		req.Temperature = 0.7
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = 1000
	}

	// Process request
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	resp, err := h.aiRouter.Complete(ctx, &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to complete request: %v", err))
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// GetModels handles GET /api/v1/ai/models
// @Summary Get available AI models
// @Description Get list of available AI models from all providers
// @Tags AI
// @Accept json
// @Produce json
// @Success 200 {object} ModelsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ai/models [get]
func (h *AIHandler) GetModels(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	models, err := h.aiRouter.GetAvailableModels(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get models: %v", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"models": models,
		"count":  len(models),
	})
}

// HealthCheck handles GET /api/v1/ai/health
// @Summary Check AI providers health
// @Description Check the health status of all AI providers
// @Tags AI
// @Accept json
// @Produce json
// @Success 200 {object} ai.ProviderHealth
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ai/health [get]
func (h *AIHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	health := h.aiRouter.HealthCheck(ctx)
	respondJSON(w, http.StatusOK, health)
}

// PullModel handles POST /api/v1/ai/models/pull
// @Summary Pull/download an AI model
// @Description Download a model from Ollama
// @Tags AI
// @Accept json
// @Produce json
// @Param request body PullModelRequest true "Model pull request"
// @Success 200 {object} PullModelResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ai/models/pull [post]
func (h *AIHandler) PullModel(w http.ResponseWriter, r *http.Request) {
	var req PullModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Model == "" {
		respondError(w, http.StatusBadRequest, "Model name is required")
		return
	}

	// Get local provider (Ollama)
	ctx, cancel := context.WithTimeout(r.Context(), 300*time.Second) // 5 minutes for model download
	defer cancel()

	provider, err := h.aiRouter.SelectProvider(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to select provider: %v", err))
		return
	}

	// Cast to OllamaProvider to access PullModel method
	if ollamaProvider, ok := provider.(*providers.OllamaProvider); ok {
		err = ollamaProvider.PullModel(ctx, req.Model)
		if err != nil {
			respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to pull model: %v", err))
			return
		}
	} else {
		respondError(w, http.StatusBadRequest, "Model pulling only supported for local provider")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"model":     req.Model,
		"status":    "downloaded",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// UpdateSettings handles PUT /api/v1/ai/settings
// @Summary Update AI settings
// @Description Update AI configuration settings
// @Tags AI
// @Accept json
// @Produce json
// @Param settings body ai.Config true "AI settings"
// @Success 200 {object} ai.Config
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ai/settings [put]
func (h *AIHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var config ai.Config
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate config
	if config.Mode != ai.ModeAuto && config.Mode != ai.ModeCloud &&
		config.Mode != ai.ModeLocal && config.Mode != ai.ModeEnterprise {
		respondError(w, http.StatusBadRequest, "Invalid mode")
		return
	}

	// Update configuration
	h.aiRouter.UpdateConfig(&config)

	respondJSON(w, http.StatusOK, config)
}

// GetSettings handles GET /api/v1/ai/settings
// @Summary Get AI settings
// @Description Get current AI configuration settings
// @Tags AI
// @Accept json
// @Produce json
// @Success 200 {object} ai.Config
// @Router /api/v1/ai/settings [get]
func (h *AIHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	config := h.aiRouter.GetConfig()
	respondJSON(w, http.StatusOK, config)
}

// BatchSuggestActions handles POST /api/v1/ai/suggest-actions/batch
// @Summary Get AI action suggestions for multiple events
// @Description Analyze multiple events and return AI-generated action suggestions
// @Tags AI
// @Accept json
// @Produce json
// @Param events body []ai.Event true "Events to analyze"
// @Success 200 {object} BatchSuggestionsResponseSwagger
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ai/suggest-actions/batch [post]
func (h *AIHandler) BatchSuggestActions(w http.ResponseWriter, r *http.Request) {
	// Check if AI is enabled
	if !h.checkAIEnabled(w, r) {
		return
	}

	var events []ai.Event
	if err := json.NewDecoder(r.Body).Decode(&events); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if len(events) == 0 {
		respondError(w, http.StatusBadRequest, "At least one event is required")
		return
	}

	if len(events) > 10 {
		respondError(w, http.StatusBadRequest, "Maximum 10 events allowed per batch")
		return
	}

	// Convert to pointers
	eventPointers := make([]*ai.Event, len(events))
	for i := range events {
		eventPointers[i] = &events[i]
		// Set default values
		if eventPointers[i].ReceivedAt.IsZero() {
			eventPointers[i].ReceivedAt = time.Now()
		}
		if eventPointers[i].Metadata == nil {
			eventPointers[i].Metadata = make(map[string]interface{})
		}
	}

	// Process events
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	results, err := h.eventProcessor.BatchProcessEvents(ctx, eventPointers)
	if err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to process events: %v", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"results":   results,
		"count":     len(results),
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// Request/Response types for API

// PullModelRequest represents a request to pull a model
type PullModelRequest struct {
	Model string `json:"model"`
}

// PullModelResponse represents the response from pulling a model
type PullModelResponse struct {
	Model     string `json:"model"`
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

// ActionSuggestionsResponse represents the response from action suggestions
type ActionSuggestionsResponse struct {
	Suggestions []ai.ActionSuggestion `json:"suggestions"`
	EventID     string                `json:"event_id"`
	Timestamp   string                `json:"timestamp"`
}

// BatchSuggestionsResponse represents the response from batch action suggestions
type BatchSuggestionsResponse struct {
	Results   []*services.EventProcessingResult `json:"results"`
	Count     int                               `json:"count"`
	Timestamp string                            `json:"timestamp"`
}

// ModelsResponse represents the response from getting models
type ModelsResponse struct {
	Models []ai.Model `json:"models"`
	Count  int        `json:"count"`
}
