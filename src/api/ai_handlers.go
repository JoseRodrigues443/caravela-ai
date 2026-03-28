package api

import (
	"caravela-ai/src/ai"
	"caravela-ai/src/ai/providers"
	"caravela-ai/src/ai/services"
	"caravela-ai/src/core/database"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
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

// ollamaNameMatches reports whether an installed model id is the same logical model as configured (e.g. foo vs foo:latest).
func ollamaNameMatches(configured, installedID string) bool {
	a := strings.TrimSpace(strings.ToLower(configured))
	b := strings.TrimSpace(strings.ToLower(installedID))
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	return strings.HasPrefix(b, a+":") || strings.HasPrefix(a, b+":")
}

func (h *AIHandler) ollamaModelIsProtected(installedID string) bool {
	cfg := h.aiRouter.GetConfig()
	if cfg != nil && ollamaNameMatches(cfg.LocalModel, installedID) {
		return true
	}
	return ollamaNameMatches(h.embeddingModel(), installedID)
}

func embedModelUnavailable(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "not found") && strings.Contains(strings.ToLower(s), "model")
}

func (h *AIHandler) fallbackEmbedModel() string {
	if cfg := h.aiRouter.GetConfig(); cfg != nil && cfg.LocalModel != "" {
		return cfg.LocalModel
	}
	return ""
}

// Embed returns an embedding vector for RAG (Ollama /api/embed).
func (h *AIHandler) Embed(ctx context.Context, text string) ([]float32, error) {
	if h.ollamaLocal == nil {
		return nil, fmt.Errorf("ollama provider not configured")
	}
	primary := h.embeddingModel()
	vec, err := h.ollamaLocal.Embed(ctx, primary, text)
	if err != nil && embedModelUnavailable(err) {
		if fb := h.fallbackEmbedModel(); fb != "" && fb != primary {
			log.Printf("rag: embed model %q missing; trying chat model %q (run: ollama pull %s for best RAG)", primary, fb, primary)
			return h.ollamaLocal.Embed(ctx, fb, text)
		}
	}
	return vec, err
}

// EmbedMany embeds multiple texts in one call when supported by Ollama.
func (h *AIHandler) EmbedMany(ctx context.Context, texts []string) ([][]float32, error) {
	if h.ollamaLocal == nil {
		return nil, fmt.Errorf("ollama provider not configured")
	}
	primary := h.embeddingModel()
	out, err := h.ollamaLocal.EmbedMany(ctx, primary, texts)
	if err == nil && len(out) == len(texts) {
		return out, nil
	}
	if err != nil && embedModelUnavailable(err) {
		if fb := h.fallbackEmbedModel(); fb != "" && fb != primary {
			log.Printf("rag: embed batch %q missing; trying chat model %q", primary, fb)
			return h.ollamaLocal.EmbedMany(ctx, fb, texts)
		}
	}
	if err != nil {
		return out, err
	}
	return out, fmt.Errorf("embeddings count mismatch: got %d want %d", len(out), len(texts))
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

// CompleteInternal runs a chat completion when AI is enabled (workflows and other in-process callers).
func (h *AIHandler) CompleteInternal(ctx context.Context, req *ai.CompletionRequest) (*ai.CompletionResponse, error) {
	settings, err := h.dataStore.GetAISettings()
	if err != nil {
		return nil, fmt.Errorf("ai settings: %w", err)
	}
	if settings == nil || !settings.AllowAI {
		return nil, fmt.Errorf("AI features are disabled")
	}
	if req.Model == "" {
		if c := h.aiRouter.GetConfig(); c != nil && c.LocalModel != "" {
			req.Model = c.LocalModel
		}
	}
	if req.Temperature == 0 {
		req.Temperature = 0.25
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = 2000
	}
	return h.aiRouter.Complete(ctx, req)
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

	localModel := ""
	embeddingModel := h.embeddingModel()
	if c := h.aiRouter.GetConfig(); c != nil {
		localModel = c.LocalModel
	}

	loadedIDs := []string{}
	if h.ollamaLocal != nil {
		if running, err := h.ollamaLocal.ListRunningModels(ctx); err == nil {
			for _, rm := range running {
				id := rm.Model
				if id == "" {
					id = rm.Name
				}
				if id != "" {
					loadedIDs = append(loadedIDs, id)
				}
			}
		}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"models":             models,
		"count":              len(models),
		"local_model":        localModel,
		"embedding_model":    embeddingModel,
		"loaded_model_ids":   loadedIDs,
	})
}

// defaultRecommendedPullTags matches Makefile OLLAMA_MODELS (chat + embed).
var defaultRecommendedPullTags = []string{
	"llama3.2:3b",
	"phi3.5:3.8b",
	"gemma2:2b",
	"nomic-embed-text",
}

func recommendedPullTagsFromEnv() []string {
	raw := os.Getenv("CARAVELA_OLLAMA_PULL_SUGGESTIONS")
	if raw == "" {
		return defaultRecommendedPullTags
	}
	var out []string
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return defaultRecommendedPullTags
	}
	return out
}

// GetRecommendedPulls handles GET /api/v1/ai/models/recommended-pulls
// @Summary Suggested Ollama model tags for pull UI
// @Description Returns tags users can pull; override with CARAVELA_OLLAMA_PULL_SUGGESTIONS (comma-separated)
// @Tags AI
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/ai/models/recommended-pulls [get]
func (h *AIHandler) GetRecommendedPulls(w http.ResponseWriter, r *http.Request) {
	tags := recommendedPullTagsFromEnv()
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"tags": tags,
	})
}

// AppMemoryStats is Go runtime memory for the Caravela backend process.
type AppMemoryStats struct {
	HeapAllocBytes uint64 `json:"heap_alloc_bytes"`
	HeapSysBytes   uint64 `json:"heap_sys_bytes"`
	SysBytes       uint64 `json:"sys_bytes"`
}

// OllamaResourceStats aggregates disk usage of installed models and RAM usage of loaded models.
type OllamaResourceStats struct {
	ModelsListError        string `json:"models_list_error,omitempty"`
	ModelsOnDiskBytesTotal int64  `json:"models_on_disk_bytes_total"`
	OllamaModelCount       int    `json:"ollama_model_count"`

	RunningQueryError      string `json:"running_query_error,omitempty"`
	LoadedMemoryBytesTotal int64  `json:"loaded_memory_bytes_total"`
	LoadedModels           []providers.OllamaRunningModel `json:"loaded_models"`
}

// AIResourceStatsResponse is returned by GET /api/v1/ai/resources.
type AIResourceStatsResponse struct {
	App    AppMemoryStats      `json:"app"`
	Ollama OllamaResourceStats `json:"ollama"`
}

// GetResourceStats handles GET /api/v1/ai/resources
// @Summary App and Ollama resource usage (memory / disk)
// @Tags AI
// @Produce json
// @Success 200 {object} AIResourceStatsResponse
// @Router /api/v1/ai/resources [get]
func (h *AIHandler) GetResourceStats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	out := AIResourceStatsResponse{
		App: AppMemoryStats{
			HeapAllocBytes: ms.HeapAlloc,
			HeapSysBytes:   ms.HeapSys,
			SysBytes:       ms.Sys,
		},
	}

	models, err := h.aiRouter.GetAvailableModels(ctx)
	if err != nil {
		out.Ollama.ModelsListError = err.Error()
	} else {
		for _, m := range models {
			if m.Provider != "ollama" {
				continue
			}
			out.Ollama.ModelsOnDiskBytesTotal += m.Size
			out.Ollama.OllamaModelCount++
		}
	}

	if h.ollamaLocal == nil {
		respondJSON(w, http.StatusOK, out)
		return
	}

	loaded, err := h.ollamaLocal.ListRunningModels(ctx)
	if err != nil {
		out.Ollama.RunningQueryError = err.Error()
		respondJSON(w, http.StatusOK, out)
		return
	}

	out.Ollama.LoadedModels = loaded
	for _, lm := range loaded {
		n := lm.Size
		if lm.SizeVRAM > n {
			n = lm.SizeVRAM
		}
		out.Ollama.LoadedMemoryBytesTotal += n
	}

	respondJSON(w, http.StatusOK, out)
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

// DeleteAIModel handles POST /api/v1/ai/models/delete
// @Summary Remove an installed Ollama model from disk
// @Description Cannot delete the configured chat or embedding model
// @Tags AI
// @Accept json
// @Produce json
// @Param request body PullModelRequest true "Same shape: { \"model\": \"name:tag\" }"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /api/v1/ai/models/delete [post]
func (h *AIHandler) DeleteAIModel(w http.ResponseWriter, r *http.Request) {
	var req PullModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.Model == "" {
		respondError(w, http.StatusBadRequest, "Model name is required")
		return
	}
	if h.ollamaModelIsProtected(req.Model) {
		respondError(w, http.StatusConflict, "Cannot delete the configured chat or embedding model. Change AI settings first.")
		return
	}
	if h.ollamaLocal == nil {
		respondError(w, http.StatusInternalServerError, "Ollama not configured")
		return
	}
	log.Printf("ai: delete model start model=%q", req.Model)
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	if err := h.ollamaLocal.DeleteModel(ctx, req.Model); err != nil {
		log.Printf("ai: delete model failed model=%q: %v", req.Model, err)
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to delete model: %v", err))
		return
	}
	log.Printf("ai: delete model ok model=%q", req.Model)
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"model":   req.Model,
		"status":  "deleted",
		"deleted": true,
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
