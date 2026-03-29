package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"caravela-ai/src/ai"
	"caravela-ai/src/core/database"
	"caravela-ai/src/integrations"
	"caravela-ai/src/rag"
	"caravela-ai/src/scheduler"
)

// Handler holds dependencies for API handlers
type Handler struct {
	repo      *database.Repository
	store     database.DataStore
	aiHandler *AIHandler
	rag       *rag.Service
	wsHub     *WebSocketHub
	scheduler *scheduler.Scheduler
}

type aiEmbedAdapter struct {
	h *AIHandler
}

func (a *aiEmbedAdapter) Embed(ctx context.Context, text string) ([]float32, error) {
	return a.h.Embed(ctx, text)
}

func (a *aiEmbedAdapter) EmbedMany(ctx context.Context, texts []string) ([][]float32, error) {
	return a.h.EmbedMany(ctx, texts)
}

// NewHandler creates a new API handler
func NewHandler(repo *database.Repository, store database.DataStore, sched *scheduler.Scheduler) *Handler {
	aiHandler := NewAIHandler(store)
	embedModel := "nomic-embed-text"
	chatModel := "llama3.2:3b"
	if cfg := aiHandler.aiRouter.GetConfig(); cfg != nil {
		if cfg.EmbeddingModel != "" {
			embedModel = cfg.EmbeddingModel
		}
		if cfg.LocalModel != "" {
			chatModel = cfg.LocalModel
		}
	}
	ragSvc := rag.NewService(store.GetStore().DB(), &aiEmbedAdapter{aiHandler}, aiHandler.aiRouter, embedModel, chatModel)
	ragSvc.AllowAI = func() bool {
		s, err := store.GetAISettings()
		return err == nil && s != nil && s.AllowAI
	}

	return &Handler{
		repo:      repo,
		store:     store,
		aiHandler: aiHandler,
		rag:       ragSvc,
		scheduler: sched,
	}
}

// SetWebSocketHub sets the WebSocket hub for real-time notifications
func (h *Handler) SetWebSocketHub(wsHub *WebSocketHub) {
	h.wsHub = wsHub
}

// Response helpers
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			// Log error but don't fail the request since headers are already written
			log.Printf("Failed to encode JSON response: %v", err)
		}
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// Helper function to convert IntegrationSettings to response format
func (h *Handler) buildIntegrationSettingsResponse(settings *database.IntegrationSettings) (IntegrationSettingsResponse, error) {
	customSettings, err := settings.GetCustomSettings()
	if err != nil {
		return IntegrationSettingsResponse{}, err
	}

	var lastFetchTimeStr *string
	if settings.LastFetchTime != nil {
		timeStr := settings.LastFetchTime.Format(time.RFC3339)
		lastFetchTimeStr = &timeStr
	}

	return IntegrationSettingsResponse{
		ID:              settings.ID,
		ServiceID:       settings.ServiceID,
		FetchInterval:   settings.FetchInterval,
		Enabled:         settings.Enabled,
		CustomSettings:  customSettings.Settings,
		LastFetchTime:   lastFetchTimeStr,
		LastFetchStatus: settings.LastFetchStatus,
		LastFetchError:  settings.LastFetchError,
		CreatedAt:       settings.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       settings.UpdatedAt.Format(time.RFC3339),
	}, nil
}

// buildConfiguredIntegrationForService creates and initializes an integration instance
// using a service's saved config merged with its persisted credentials.
func (h *Handler) buildConfiguredIntegrationForService(service *database.Service) (integrations.Integration, error) {
	if service == nil {
		return nil, fmt.Errorf("service is required")
	}

	integrationType := integrations.GetIntegrationByName(service.Type)
	if integrationType == nil {
		return nil, fmt.Errorf("integration type '%s' not supported", service.Type)
	}

	integration, ok := reflect.New(integrationType).Interface().(integrations.Integration)
	if !ok {
		return nil, fmt.Errorf("failed to create integration instance")
	}

	serviceConfig, err := service.GetConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to get service config: %w", err)
	}

	mergedConfig := make(map[string]interface{})
	if serviceConfig != nil && serviceConfig.Settings != nil {
		for k, v := range serviceConfig.Settings {
			mergedConfig[k] = v
		}
	}

	credentials, err := h.store.GetCredentialsByServiceID(service.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get service credentials: %w", err)
	}

	for _, cred := range credentials {
		var credData database.CredentialData
		if err := json.Unmarshal(cred.SecretData, &credData); err != nil {
			return nil, fmt.Errorf("failed to parse credential data: %w", err)
		}
		for k, v := range credData.Credentials {
			mergedConfig[k] = v
		}
	}

	if err := integration.Initialize(mergedConfig); err != nil {
		return nil, fmt.Errorf("failed to initialize integration: %w", err)
	}
	if err := integration.Validate(); err != nil {
		return nil, fmt.Errorf("integration validation failed: %w", err)
	}

	return integration, nil
}

// getDefaultIntervalForServiceType returns the default fetch interval for a service type
func (h *Handler) getDefaultIntervalForServiceType(serviceType string) string {
	switch serviceType {
	case "github":
		return "1h" // GitHub changes frequently
	case "gitlab":
		return "2h" // GitLab is more stable
	case "jira":
		return "4h" // JIRA updates less frequently
	case "slack":
		return "30m" // Slack messages are real-time
	case "zapier":
		return "1h" // Zapier automation monitoring
	case "n8n":
		return "1h" // n8n workflow monitoring
	default:
		return "2h" // Conservative default
	}
}

// EnsureIntegrationSettings creates default settings for all services that don't have them
func (h *Handler) EnsureIntegrationSettings() error {
	// Get all services
	services, err := h.store.GetServices()
	if err != nil {
		return fmt.Errorf("failed to get services: %w", err)
	}

	// Check each service for settings
	for _, service := range services {
		settings, err := h.store.GetIntegrationSettings(service.ID)
		if err != nil {
			log.Printf("Error checking settings for service %d (%s): %v", service.ID, service.Name, err)
			continue
		}

		// If no settings exist, create default ones
		if settings == nil {
			defaultInterval := h.getDefaultIntervalForServiceType(service.Type)
			defaultSettings := &database.IntegrationSettings{
				ServiceID:     service.ID,
				FetchInterval: defaultInterval,
				Enabled:       true,
			}

			// Set empty custom settings
			customSettings := &database.IntegrationCustomSettings{
				Settings: make(map[string]interface{}),
			}
			if err := defaultSettings.SetCustomSettings(customSettings); err != nil {
				log.Printf("Failed to set custom settings for service %d (%s): %v", service.ID, service.Name, err)
				continue
			}

			// Create the settings
			if err := h.store.CreateIntegrationSettings(defaultSettings); err != nil {
				log.Printf("Failed to create settings for service %d (%s): %v", service.ID, service.Name, err)
				continue
			}

			log.Printf("Created default integration settings for service %d (%s) with interval %s",
				service.ID, service.Name, defaultInterval)
		}
	}

	return nil
}

// GetIssues handles GET /api/issues
// @Summary Get all issues
// @Description Get paginated list of all issues from integrated services
// @Tags Issues
// @Accept json
// @Produce json
// @Param limit query int false "Number of items to return (max 100)" default(50)
// @Param offset query int false "Number of items to skip" default(0)
// @Success 200 {object} IssuesResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/issues [get]
func (h *Handler) GetIssues(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)

	issues, err := h.repo.GetAllIssues(limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data":   issues,
		"limit":  limit,
		"offset": offset,
		"count":  len(issues),
	})
}

// GetIssueByID handles GET /api/issues/{id}
// @Summary Get issue by ID
// @Description Get a specific issue by its ID
// @Tags Issues
// @Accept json
// @Produce json
// @Param id path string true "Issue ID"
// @Success 200 {object} integrations.GenericIssue
// @Failure 404 {object} ErrorResponse
// @Router /api/issues/{id} [get]
func (h *Handler) GetIssueByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	issue, err := h.repo.GetIssueByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, issue)
}

// GetPullRequests handles GET /api/pull-requests
// @Summary Get all pull requests
// @Description Get paginated list of all pull requests from integrated services
// @Tags Pull Requests
// @Accept json
// @Produce json
// @Param limit query int false "Number of items to return (max 100)" default(50)
// @Param offset query int false "Number of items to skip" default(0)
// @Success 200 {object} PullRequestsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/pull-requests [get]
func (h *Handler) GetPullRequests(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)

	prs, err := h.repo.GetAllPullRequests(limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data":   prs,
		"limit":  limit,
		"offset": offset,
		"count":  len(prs),
	})
}

// GetPullRequestByID handles GET /api/pull-requests/{id}
// @Summary Get pull request by ID
// @Description Get a specific pull request by its ID
// @Tags Pull Requests
// @Accept json
// @Produce json
// @Param id path string true "Pull Request ID"
// @Success 200 {object} integrations.GenericPullRequest
// @Failure 404 {object} ErrorResponse
// @Router /api/pull-requests/{id} [get]
func (h *Handler) GetPullRequestByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	pr, err := h.repo.GetPullRequestByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, pr)
}

// GetWorkItems handles GET /api/work-items
// @Summary Get all work items
// @Description Get paginated list of all work items from integrated services
// @Tags Work Items
// @Accept json
// @Produce json
// @Param limit query int false "Number of items to return (max 100)" default(50)
// @Param offset query int false "Number of items to skip" default(0)
// @Success 200 {object} WorkItemsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/work-items [get]
func (h *Handler) GetWorkItems(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)

	items, err := h.repo.GetAllWorkItems(limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data":   items,
		"limit":  limit,
		"offset": offset,
		"count":  len(items),
	})
}

// GetNotifications handles GET /api/notifications
// @Summary Get all notifications
// @Description Get paginated list of all notifications from integrated services
// @Tags Notifications
// @Accept json
// @Produce json
// @Param limit query int false "Number of items to return (max 100)" default(50)
// @Param offset query int false "Number of items to skip" default(0)
// @Param unread query boolean false "Filter unread notifications only"
// @Success 200 {object} NotificationsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/notifications [get]
func (h *Handler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	unreadOnly := r.URL.Query().Get("unread") == "true"

	notifications, err := h.repo.GetAllNotifications(limit, offset, unreadOnly)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data":   notifications,
		"limit":  limit,
		"offset": offset,
		"count":  len(notifications),
	})
}

// GetMessages handles GET /api/messages
// @Summary Get all messages
// @Description Get paginated list of all messages from integrated services
// @Tags Messages
// @Accept json
// @Produce json
// @Param limit query int false "Number of items to return (max 100)" default(50)
// @Param offset query int false "Number of items to skip" default(0)
// @Param channel query string false "Filter by channel ID"
// @Success 200 {object} MessagesResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/messages [get]
func (h *Handler) GetMessages(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	channelID := r.URL.Query().Get("channel")

	messages, err := h.repo.GetAllMessages(limit, offset, channelID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data":   messages,
		"limit":  limit,
		"offset": offset,
		"count":  len(messages),
	})
}

// GetChannels handles GET /api/channels
// @Summary Get all channels
// @Description Get paginated list of all channels from integrated services
// @Tags Channels
// @Accept json
// @Produce json
// @Param limit query int false "Number of items to return (max 100)" default(50)
// @Param offset query int false "Number of items to skip" default(0)
// @Success 200 {object} ChannelsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/channels [get]
func (h *Handler) GetChannels(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)

	channels, err := h.repo.GetAllChannels(limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data":   channels,
		"limit":  limit,
		"offset": offset,
		"count":  len(channels),
	})
}

// GetStats handles GET /api/stats
// @Summary Get system statistics
// @Description Get statistics about the system data
// @Tags System
// @Accept json
// @Produce json
// @Success 200 {object} StatsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/stats [get]
func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.GetStats()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, stats)
}

// HealthCheck handles GET /api/health
// @Summary Health check
// @Description Check if the API is running
// @Tags System
// @Accept json
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /api/health [get]
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

// parsePagination extracts limit and offset from query parameters
func parsePagination(r *http.Request) (limit, offset int) {
	limit = 50 // default
	offset = 0

	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
			if limit > 100 {
				limit = 100 // max limit
			}
		}
	}

	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	return limit, offset
}

// GetRecentNotifications handles GET /api/notifications/recent
// @Summary Get recent notifications
// @Description Get notifications from the last 2 hours
// @Tags Notifications
// @Accept json
// @Produce json
// @Param limit query int false "Number of items to return (max 50)" default(10)
// @Success 200 {object} NotificationsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/notifications/recent [get]
func (h *Handler) GetRecentNotifications(w http.ResponseWriter, r *http.Request) {
	limit := 10 // default
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
			if limit > 50 {
				limit = 50 // max limit
			}
		}
	}

	notifications, err := h.repo.GetRecentNotifications(limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data":  notifications,
		"limit": limit,
		"count": len(notifications),
	})
}

// GetAISuggestions handles GET /api/ai/suggestions
// @Summary Get AI suggestions
// @Description Get AI-generated suggestions for workflow optimization based on recent activity
// @Tags AI
// @Accept json
// @Produce json
// @Success 200 {object} AISuggestionsResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/ai/suggestions [get]
func (h *Handler) GetAISuggestions(w http.ResponseWriter, r *http.Request) {
	// Check if AI is enabled
	settings, err := h.store.GetAISettings()
	if err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to check AI settings: %v", err))
		return
	}

	if !settings.AllowAI {
		respondError(w, http.StatusForbidden, "AI features are disabled. Please enable AI in settings to use this feature.")
		return
	}

	if h.rag != nil {
		list, err := h.rag.ListActive(8, 0)
		if err == nil && len(list) > 0 {
			titles := make([]string, 0, len(list))
			for _, s := range list {
				titles = append(titles, s.Title)
			}
			respondJSON(w, http.StatusOK, map[string]interface{}{
				"suggestion": strings.Join(titles, " · "),
				"timestamp":  time.Now().Format(time.RFC3339),
				"insights":   list,
			})
			return
		}
	}

	// Get open Pull Requests to analyze (max 5)
	prs, err := h.repo.GetAllPullRequests(5, 0)
	if err != nil {
		log.Printf("Failed to get PRs: %v", err)
	}

	// Get open Issues to analyze (max 5)
	issues, err := h.repo.GetAllIssues(5, 0)
	if err != nil {
		log.Printf("Failed to get issues: %v", err)
	}

	// Get recent unread messages to analyze (max 5)
	messages, err := h.repo.GetAllMessages(5, 0, "")
	if err != nil {
		log.Printf("Failed to get messages: %v", err)
	}

	var promptBuilder strings.Builder
	promptBuilder.WriteString("Context:\n")

	if len(prs) > 0 {
		promptBuilder.WriteString(fmt.Sprintf("- %d Open Pull Requests:\n", len(prs)))
		for _, pr := range prs {
			promptBuilder.WriteString(fmt.Sprintf("  * [%s] %s\n", pr.Source, pr.Title))
		}
	}

	if len(issues) > 0 {
		promptBuilder.WriteString(fmt.Sprintf("- %d Open Issues:\n", len(issues)))
		for _, issue := range issues {
			promptBuilder.WriteString(fmt.Sprintf("  * [%s] %s\n", issue.Source, issue.Title))
		}
	}

	if len(messages) > 0 {
		promptBuilder.WriteString(fmt.Sprintf("- %d Messages:\n", len(messages)))
		for _, msg := range messages {
			author := "Someone"
			if msg.Author != nil {
				author = msg.Author.DisplayName
				if author == "" {
					author = msg.Author.Username
				}
			}
			promptBuilder.WriteString(fmt.Sprintf("  * %s in %s\n", author, msg.Channel))
		}
	}

	if promptBuilder.Len() == len("Context:\n") {
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"suggestion": "No recent pending workload. You are all caught up!",
			"timestamp":  time.Now().Format(time.RFC3339),
		})
		return
	}

	promptBuilder.WriteString("\nPlease write a single, friendly, concise sentence summarizing what the user has pending to review or analyze. (e.g., 'You have 3 MRs to review, and John left a message'). Do not include any pleasantries or introductory text. Just the summary.")

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	model := "llama3.2:3b"
	if config := h.aiHandler.aiRouter.GetConfig(); config != nil {
		model = config.LocalModel
	}

	req := &ai.CompletionRequest{
		Model: model,
		Messages: []ai.Message{
			{Role: "system", Content: "You are a helpful engineering assistant."},
			{Role: "user", Content: promptBuilder.String()},
		},
		Temperature: 0.7,
		MaxTokens:   150,
	}

	resp, err := h.aiHandler.aiRouter.Complete(ctx, req)
	if err != nil {
		// Fallback to simple suggestion if AI processing fails
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"suggestion": "AI processing temporarily unavailable. Check your Ollama connection.",
			"timestamp":  time.Now().Format(time.RFC3339),
			"error":      err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"suggestion":      resp.Content,
		"events_analyzed": len(prs) + len(issues) + len(messages),
		"timestamp":       time.Now().Format(time.RFC3339),
	})
}

// ListAISuggestionsV1 handles GET /api/v1/ai/suggestions
func (h *Handler) ListAISuggestionsV1(w http.ResponseWriter, r *http.Request) {
	if !h.aiHandler.checkAIEnabled(w, r) {
		return
	}
	if h.rag == nil {
		respondJSON(w, http.StatusOK, map[string]interface{}{"data": []any{}, "count": 0})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	list, err := h.rag.ListActive(limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"data": list, "count": len(list)})
}

// PatchAISuggestionV1 handles PATCH /api/v1/ai/suggestions/{id}
func (h *Handler) PatchAISuggestionV1(w http.ResponseWriter, r *http.Request) {
	// Dismiss/update does not invoke models; do not gate on allow_ai (dismiss must work even if AI is off).
	if h.rag == nil {
		respondError(w, http.StatusServiceUnavailable, "Insight service unavailable")
		return
	}
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "missing suggestion id")
		return
	}
	var req struct {
		State       *string   `json:"state"`
		Tags        *[]string `json:"tags"`
		PinnedUntil *string   `json:"pinned_until"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	var pinned *time.Time
	if req.PinnedUntil != nil && *req.PinnedUntil != "" {
		t, err := time.Parse(time.RFC3339Nano, *req.PinnedUntil)
		if err != nil {
			t, err = time.Parse(time.RFC3339, *req.PinnedUntil)
		}
		if err == nil {
			pinned = &t
		}
	}
	if err := h.rag.Patch(id, req.State, req.Tags, pinned); err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// PostRAGChat handles POST /api/v1/ai/rag/chat — answer a question using retrieved integration chunks + LLM.
func (h *Handler) PostRAGChat(w http.ResponseWriter, r *http.Request) {
	if !h.aiHandler.checkAIEnabled(w, r) {
		return
	}
	if h.rag == nil {
		respondError(w, http.StatusServiceUnavailable, "RAG service unavailable")
		return
	}
	var body struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	msg := strings.TrimSpace(body.Message)
	if msg == "" {
		respondError(w, http.StatusBadRequest, "message is required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	res, err := h.rag.ChatAnswer(ctx, msg)
	if err != nil {
		if err.Error() == "empty question" {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, res)
}

// GetIntegrationSchemas handles GET /api/integrations/schemas
// @Summary Get available integration schemas
// @Description Get the configuration schemas for all available integrations
// @Tags Integrations
// @Accept json
// @Produce json
// @Success 200 {object} IntegrationSchemasResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/integrations/schemas [get]
func (h *Handler) GetIntegrationSchemas(w http.ResponseWriter, r *http.Request) {
	schemas := make([]integrations.IntegrationSchema, 0)

	for _, typeName := range integrations.RegisteredIntegrationNames() {
		integrationType := integrations.GetIntegrationByName(typeName)
		if integrationType == nil {
			continue
		}

		// Create a new instance of the integration
		integration, ok := reflect.New(integrationType).Interface().(integrations.Integration)
		if !ok {
			continue
		}

		schema := integration.GetSchema()
		schema.Actions = integration.GetActions()
		schemas = append(schemas, schema)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"schemas": schemas,
		"count":   len(schemas),
	})
}

// GetIntegrationSchema handles GET /api/integrations/schemas/{type}
// @Summary Get integration schema by type
// @Description Get the configuration schema for a specific integration type
// @Tags Integrations
// @Accept json
// @Produce json
// @Param type path string true "Integration type"
// @Success 200 {object} integrations.IntegrationSchema
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/integrations/schemas/{type} [get]
func (h *Handler) GetIntegrationSchema(w http.ResponseWriter, r *http.Request) {
	integrationType := r.PathValue("type")

	integrationTypeRef := integrations.GetIntegrationByName(integrationType)
	if integrationTypeRef == nil {
		respondError(w, http.StatusNotFound, fmt.Sprintf("Integration type '%s' not found", integrationType))
		return
	}

	// Create a new instance of the integration
	integration, ok := reflect.New(integrationTypeRef).Interface().(integrations.Integration)
	if !ok {
		respondError(w, http.StatusInternalServerError, "Failed to create integration instance")
		return
	}

	schema := integration.GetSchema()
	schema.Actions = integration.GetActions()
	respondJSON(w, http.StatusOK, schema)
}

// GetServices handles GET /api/integrations/services
// @Summary Get all registered services
// @Description Get all registered integration services
// @Tags Integrations
// @Accept json
// @Produce json
// @Success 200 {object} ServicesResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/integrations/services [get]
func (h *Handler) GetServices(w http.ResponseWriter, r *http.Request) {
	services, err := h.store.GetServices()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Add credentials with placeholders for each service
	servicesWithCredentials := make([]map[string]interface{}, len(services))
	for i, service := range services {
		// Decode and flatten the configuration
		var configData map[string]interface{}
		if len(service.Config) > 0 {
			var serviceConfig database.ServiceConfig
			if err := json.Unmarshal(service.Config, &serviceConfig); err == nil {
				configData = serviceConfig.Settings
			}
		}

		serviceData := map[string]interface{}{
			"id":          service.ID,
			"type":        service.Type,
			"name":        service.Name,
			"description": service.Description,
			"endpoint":    service.Endpoint,
			"active":      service.Active,
			"config":      configData, // Flattened configuration
			"created_at":  service.CreatedAt,
			"updated_at":  service.UpdatedAt,
		}

		// Get credentials for this service and add them with placeholders
		credentials, err := h.store.GetCredentialsByServiceID(service.ID)
		if err == nil && len(credentials) > 0 {
			credentialData := make(map[string]string)
			for _, cred := range credentials {
				var credData database.CredentialData
				if err := json.Unmarshal(cred.SecretData, &credData); err == nil {
					// Replace actual values with placeholders
					for key := range credData.Credentials {
						credentialData[key] = "__CARAVELA_SECRET__"
					}
				}
			}
			serviceData["credentials"] = credentialData
		}

		servicesWithCredentials[i] = serviceData
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"services": servicesWithCredentials,
		"count":    len(services),
	})
}

// RegisterService handles POST /api/integrations/services
// @Summary Register a new integration service
// @Description Register a new integration service with configuration and credentials
// @Tags Integrations
// @Accept json
// @Produce json
// @Param service body ServiceRegistrationRequest true "Service registration data"
// @Success 201 {object} database.Service
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/integrations/services [post]
func (h *Handler) RegisterService(w http.ResponseWriter, r *http.Request) {
	var req ServiceRegistrationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate the integration type exists
	integrationType := integrations.GetIntegrationByName(req.Type)
	if integrationType == nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Integration type '%s' not supported", req.Type))
		return
	}

	// Create integration instance to validate configuration
	integration, ok := reflect.New(integrationType).Interface().(integrations.Integration)
	if !ok {
		respondError(w, http.StatusInternalServerError, "Failed to create integration instance")
		return
	}

	// Merge configuration and credentials
	config := make(map[string]interface{})
	for k, v := range req.Configuration {
		config[k] = v
	}
	for k, v := range req.Credentials {
		config[k] = v
	}

	// Initialize and validate the integration
	if err := integration.Initialize(config); err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Invalid configuration: %s", err.Error()))
		return
	}

	if err := integration.Validate(); err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Validation failed: %s", err.Error()))
		return
	}

	// Create service configuration
	serviceConfig := &database.ServiceConfig{
		Settings: req.Configuration,
	}

	// Create the service
	service := &database.Service{
		Type:        req.Type,
		Name:        req.Name,
		Description: req.Description,
		Endpoint:    req.Endpoint,
		Active:      req.Active,
	}

	if err := service.SetConfig(serviceConfig); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to set service configuration")
		return
	}

	// Save the service
	if err := h.store.CreateService(service); err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create service: %s", err.Error()))
		return
	}

	// Save credentials if provided
	if len(req.Credentials) > 0 {
		credentialData := &database.CredentialData{
			Credentials: req.Credentials,
		}

		credentialDataBytes, err := json.Marshal(credentialData)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "Failed to marshal credentials")
			return
		}

		credential := &database.Credential{
			ServiceID:   service.ID,
			Name:        fmt.Sprintf("%s credentials", req.Name),
			Description: "Auto-generated credentials for service registration",
			SecretData:  credentialDataBytes,
		}

		if err := h.store.CreateCredential(credential); err != nil {
			respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to save credentials: %s", err.Error()))
			return
		}
	}

	respondJSON(w, http.StatusCreated, service)
}

// GetServiceByID handles GET /api/integrations/services/{id}
// @Summary Get service by ID
// @Description Get a specific integration service by its ID
// @Tags Integrations
// @Accept json
// @Produce json
// @Param id path int true "Service ID"
// @Success 200 {object} database.Service
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/integrations/services/{id} [get]
func (h *Handler) GetServiceByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	service, err := h.store.GetServiceByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	if service == nil {
		respondError(w, http.StatusNotFound, "Service not found")
		return
	}

	// Get credentials for this service and add them to the response
	credentials, err := h.store.GetCredentialsByServiceID(id)
	if err != nil {
		// Log error but don't fail the request
		fmt.Printf("Warning: Failed to get credentials for service %d: %v\n", id, err)
	}

	// Decode and flatten the configuration
	var configData map[string]interface{}
	if len(service.Config) > 0 {
		var serviceConfig database.ServiceConfig
		if err := json.Unmarshal(service.Config, &serviceConfig); err == nil {
			configData = serviceConfig.Settings
		}
	}

	// Create response with credentials (using placeholders for secrets)
	response := map[string]interface{}{
		"id":          service.ID,
		"type":        service.Type,
		"name":        service.Name,
		"description": service.Description,
		"endpoint":    service.Endpoint,
		"active":      service.Active,
		"config":      configData, // Flattened configuration
		"created_at":  service.CreatedAt,
		"updated_at":  service.UpdatedAt,
	}

	// Add credentials with secret placeholders
	if len(credentials) > 0 {
		credentialData := make(map[string]string)
		for _, cred := range credentials {
			var credData database.CredentialData
			if err := json.Unmarshal(cred.SecretData, &credData); err == nil {
				// Replace actual values with placeholders
				for key := range credData.Credentials {
					credentialData[key] = "__CARAVELA_SECRET__"
				}
			}
		}
		response["credentials"] = credentialData
	}

	respondJSON(w, http.StatusOK, response)
}

// UpdateService handles PUT /api/integrations/services/{id}
// @Summary Update an integration service
// @Description Update an existing integration service with new configuration
// @Tags Integrations
// @Accept json
// @Produce json
// @Param id path int true "Service ID"
// @Param service body ServiceUpdateRequest true "Service update data"
// @Success 200 {object} database.Service
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/integrations/services/{id} [put]
func (h *Handler) UpdateService(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	var req ServiceUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Get the existing service
	existingService, err := h.store.GetServiceByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	if existingService == nil {
		respondError(w, http.StatusNotFound, "Service not found")
		return
	}

	// Update service fields if provided
	if req.Name != "" {
		existingService.Name = req.Name
	}
	if req.Description != "" {
		existingService.Description = req.Description
	}
	if req.Endpoint != "" {
		existingService.Endpoint = req.Endpoint
	}
	if req.Active != nil {
		existingService.Active = *req.Active
	}

	// Update configuration if provided
	if req.Configuration != nil {
		serviceConfig := &database.ServiceConfig{
			Settings: req.Configuration,
		}
		if err := existingService.SetConfig(serviceConfig); err != nil {
			respondError(w, http.StatusInternalServerError, "Failed to update service configuration")
			return
		}
	}

	// Update credentials if provided
	if len(req.Credentials) > 0 {
		// Get existing credentials
		credentials, err := h.store.GetCredentialsByServiceID(id)
		if err != nil {
			// If no credentials exist, create new ones (filter out __CARAVELA_SECRET__ values)
			filteredCredentials := make(map[string]string)
			for key, value := range req.Credentials {
				if value != "__CARAVELA_SECRET__" {
					filteredCredentials[key] = value
				}
			}

			if len(filteredCredentials) > 0 {
				credentialData := &database.CredentialData{
					Credentials: filteredCredentials,
				}

				credentialDataBytes, err := json.Marshal(credentialData)
				if err != nil {
					respondError(w, http.StatusInternalServerError, "Failed to marshal credentials")
					return
				}

				credential := &database.Credential{
					ServiceID:   existingService.ID,
					Name:        fmt.Sprintf("%s credentials", existingService.Name),
					Description: "Auto-generated credentials for service registration",
					SecretData:  credentialDataBytes,
				}

				if err := h.store.CreateCredential(credential); err != nil {
					respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to save credentials: %s", err.Error()))
					return
				}
			}
		} else {
			// Update existing credentials - preserve __CARAVELA_SECRET__ values
			for i := range credentials {
				var existingCredData database.CredentialData
				if err := json.Unmarshal(credentials[i].SecretData, &existingCredData); err != nil {
					respondError(w, http.StatusInternalServerError, "Failed to unmarshal existing credentials")
					return
				}

				// Merge new credentials with existing ones, preserving secrets
				mergedCredentials := make(map[string]string)
				for key, value := range existingCredData.Credentials {
					mergedCredentials[key] = value
				}

				// Update with new values, but skip __CARAVELA_SECRET__ placeholders
				for key, value := range req.Credentials {
					if value != "__CARAVELA_SECRET__" {
						mergedCredentials[key] = value
					}
				}

				credentialData := &database.CredentialData{
					Credentials: mergedCredentials,
				}

				credentialDataBytes, err := json.Marshal(credentialData)
				if err != nil {
					respondError(w, http.StatusInternalServerError, "Failed to marshal credentials")
					return
				}

				credentials[i].SecretData = credentialDataBytes
				if err := h.store.UpdateCredential(&credentials[i]); err != nil {
					respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update credentials: %s", err.Error()))
					return
				}
			}
		}
	}

	// Save the updated service
	if err := h.store.UpdateService(existingService); err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update service: %s", err.Error()))
		return
	}

	respondJSON(w, http.StatusOK, existingService)
}

// DeleteService handles DELETE /api/integrations/services/{id}
// @Summary Delete an integration service
// @Description Delete an integration service and its associated credentials
// @Tags Integrations
// @Accept json
// @Produce json
// @Param id path int true "Service ID"
// @Success 204 "Service deleted successfully"
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/integrations/services/{id} [delete]
func (h *Handler) DeleteService(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	// Check if service exists
	service, err := h.store.GetServiceByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	if service == nil {
		respondError(w, http.StatusNotFound, "Service not found")
		return
	}

	// Delete associated credentials first
	credentials, err := h.store.GetCredentialsByServiceID(id)
	if err == nil {
		for _, credential := range credentials {
			if err := h.store.DeleteCredential(credential.ID); err != nil {
				respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to delete credentials: %s", err.Error()))
				return
			}
		}
	}

	// Delete the service
	if err := h.store.DeleteService(id); err != nil {
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to delete service: %s", err.Error()))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetAISettings handles GET /api/ai/settings
// @Summary Get AI settings
// @Description Get current AI configuration settings
// @Tags AI
// @Accept json
// @Produce json
// @Success 200 {object} AISettingsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/ai/settings [get]
func (h *Handler) GetAISettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.store.GetAISettings()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, settings)
}

// UpdateAISettings handles PUT /api/ai/settings
// @Summary Update AI settings
// @Description Update AI configuration settings
// @Tags AI
// @Accept json
// @Produce json
// @Param settings body AISettingsUpdateRequest true "AI settings update data"
// @Success 200 {object} AISettingsResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/ai/settings [put]
func (h *Handler) UpdateAISettings(w http.ResponseWriter, r *http.Request) {
	var req AISettingsUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Get existing settings
	settings, err := h.store.GetAISettings()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Update fields if provided
	if req.AllowAI != nil {
		settings.AllowAI = *req.AllowAI
	}
	if req.Blacklist != nil {
		settings.Blacklist = req.Blacklist
	}

	// Save the updated settings
	if err := h.store.UpdateAISettings(settings); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, settings)
}

// Integration Settings Handlers

// GetIntegrationSettings handles GET /api/services/{id}/settings
// @Summary Get integration settings
// @Description Get integration settings for a specific service
// @Tags Integration Settings
// @Accept json
// @Produce json
// @Param id path int true "Service ID"
// @Success 200 {object} IntegrationSettingsResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/services/{id}/settings [get]
func (h *Handler) GetIntegrationSettings(w http.ResponseWriter, r *http.Request) {
	serviceID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	settings, err := h.store.GetIntegrationSettings(serviceID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// If settings don't exist, create default settings for this service
	if settings == nil {
		// First check if the service exists
		service, err := h.store.GetServiceByID(serviceID)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if service == nil {
			respondError(w, http.StatusNotFound, "Service not found")
			return
		}

		// Create default settings based on service type
		defaultInterval := h.getDefaultIntervalForServiceType(service.Type)
		defaultSettings := &database.IntegrationSettings{
			ServiceID:     serviceID,
			FetchInterval: defaultInterval,
			Enabled:       true,
		}

		// Set empty custom settings
		customSettings := &database.IntegrationCustomSettings{
			Settings: make(map[string]interface{}),
		}
		if err := defaultSettings.SetCustomSettings(customSettings); err != nil {
			respondError(w, http.StatusInternalServerError, "Failed to initialize custom settings")
			return
		}

		// Save the default settings
		if err := h.store.CreateIntegrationSettings(defaultSettings); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}

		settings = defaultSettings
	}

	response, err := h.buildIntegrationSettingsResponse(settings)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to build response")
		return
	}

	respondJSON(w, http.StatusOK, response)
}

// CreateIntegrationSettings handles POST /api/services/{id}/settings
// @Summary Create integration settings
// @Description Create integration settings for a specific service
// @Tags Integration Settings
// @Accept json
// @Produce json
// @Param id path int true "Service ID"
// @Param settings body IntegrationSettingsCreateRequest true "Integration settings data"
// @Success 201 {object} IntegrationSettingsResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/services/{id}/settings [post]
func (h *Handler) CreateIntegrationSettings(w http.ResponseWriter, r *http.Request) {
	serviceID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	var req IntegrationSettingsCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate fetch interval
	if req.FetchInterval == "" {
		req.FetchInterval = "2h" // Default interval
	}
	if _, err := time.ParseDuration(req.FetchInterval); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid fetch interval format")
		return
	}

	// Check if service exists
	service, err := h.store.GetServiceByID(serviceID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if service == nil {
		respondError(w, http.StatusNotFound, "Service not found")
		return
	}

	// Check if settings already exist
	existingSettings, err := h.store.GetIntegrationSettings(serviceID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existingSettings != nil {
		respondError(w, http.StatusConflict, "Integration settings already exist for this service")
		return
	}

	// Create settings
	settings := &database.IntegrationSettings{
		ServiceID:     serviceID,
		FetchInterval: req.FetchInterval,
		Enabled:       req.Enabled,
	}

	// Set custom settings
	customSettings := &database.IntegrationCustomSettings{
		Settings: req.CustomSettings,
	}
	if err := settings.SetCustomSettings(customSettings); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid custom settings")
		return
	}

	if err := h.store.CreateIntegrationSettings(settings); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return the created settings
	response, err := h.buildIntegrationSettingsResponse(settings)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to build response")
		return
	}

	respondJSON(w, http.StatusCreated, response)
}

// UpdateIntegrationSettings handles PUT /api/services/{id}/settings
// @Summary Update integration settings
// @Description Update integration settings for a specific service
// @Tags Integration Settings
// @Accept json
// @Produce json
// @Param id path int true "Service ID"
// @Param settings body IntegrationSettingsUpdateRequest true "Integration settings update data"
// @Success 200 {object} IntegrationSettingsResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/services/{id}/settings [put]
func (h *Handler) UpdateIntegrationSettings(w http.ResponseWriter, r *http.Request) {
	serviceID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	var req IntegrationSettingsUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Get existing settings
	settings, err := h.store.GetIntegrationSettings(serviceID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if settings == nil {
		respondError(w, http.StatusNotFound, "Integration settings not found")
		return
	}

	// Update fields if provided
	if req.FetchInterval != nil {
		if _, err := time.ParseDuration(*req.FetchInterval); err != nil {
			respondError(w, http.StatusBadRequest, "Invalid fetch interval format")
			return
		}
		settings.FetchInterval = *req.FetchInterval
	}
	if req.Enabled != nil {
		settings.Enabled = *req.Enabled
	}
	if req.CustomSettings != nil {
		customSettings := &database.IntegrationCustomSettings{
			Settings: req.CustomSettings,
		}
		if err := settings.SetCustomSettings(customSettings); err != nil {
			respondError(w, http.StatusBadRequest, "Invalid custom settings")
			return
		}
	}

	if err := h.store.UpdateIntegrationSettings(settings); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return updated settings
	response, err := h.buildIntegrationSettingsResponse(settings)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to build response")
		return
	}

	respondJSON(w, http.StatusOK, response)
}

// DeleteIntegrationSettings handles DELETE /api/services/{id}/settings
// @Summary Delete integration settings
// @Description Delete integration settings for a specific service
// @Tags Integration Settings
// @Accept json
// @Produce json
// @Param id path int true "Service ID"
// @Success 204 "No Content"
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/services/{id}/settings [delete]
func (h *Handler) DeleteIntegrationSettings(w http.ResponseWriter, r *http.Request) {
	serviceID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	// Check if settings exist
	settings, err := h.store.GetIntegrationSettings(serviceID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if settings == nil {
		respondError(w, http.StatusNotFound, "Integration settings not found")
		return
	}

	if err := h.store.DeleteIntegrationSettings(serviceID); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetAllIntegrationSettings handles GET /api/integration-settings
// @Summary Get all integration settings
// @Description Get all integration settings across all services
// @Tags Integration Settings
// @Accept json
// @Produce json
// @Success 200 {object} AllIntegrationSettingsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/integration-settings [get]
func (h *Handler) GetAllIntegrationSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.store.GetAllIntegrationSettings()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var responses []IntegrationSettingsResponse
	for _, setting := range settings {
		response, err := h.buildIntegrationSettingsResponse(&setting)
		if err != nil {
			log.Printf("Failed to build response for setting %d: %v", setting.ID, err)
			continue
		}
		responses = append(responses, response)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data":  responses,
		"count": len(responses),
	})
}

// TriggerFetch handles POST /api/services/{id}/fetch
// @Summary Trigger manual fetch
// @Description Manually trigger a data fetch for a specific service
// @Tags Integration Settings
// @Accept json
// @Produce json
// @Param id path int true "Service ID"
// @Success 202 {object} map[string]string
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/services/{id}/fetch [post]
func (h *Handler) TriggerFetch(w http.ResponseWriter, r *http.Request) {
	serviceID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	// Check if service exists
	service, err := h.store.GetServiceByID(serviceID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if service == nil {
		respondError(w, http.StatusNotFound, "Service not found")
		return
	}

	// Check if settings exist
	settings, err := h.store.GetIntegrationSettings(serviceID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if settings == nil {
		respondError(w, http.StatusNotFound, "Integration settings not found for this service")
		return
	}

	// Broadcast fetch start notification
	if h.wsHub != nil {
		h.wsHub.BroadcastNotification(NotificationMessage{
			Type:    "fetch_started",
			Message: fmt.Sprintf("Started fetching data from %s", service.Name),
			Data: map[string]interface{}{
				"service_id":   serviceID,
				"service_name": service.Name,
				"service_type": service.Type,
			},
			Timestamp: time.Now().Format(time.RFC3339),
		})
	}

	// Trigger the actual fetch asynchronously
	go func() {
		// Create a background context for the async fetch
		bgCtx := context.Background()
		if err := h.scheduler.TriggerFetch(bgCtx, serviceID); err != nil {
			log.Printf("Failed to trigger fetch for service %d: %v", serviceID, err)
		}
	}()

	// Return immediate success response - actual fetch happens asynchronously
	respondJSON(w, http.StatusAccepted, map[string]string{
		"message":   "Fetch triggered successfully",
		"service":   service.Name,
		"serviceID": fmt.Sprintf("%d", serviceID),
	})
}

// GetServiceActions handles GET /api/services/{id}/actions
// @Summary Get available actions for a service
// @Description Get all executable actions for a configured integration service
// @Tags Integrations
// @Accept json
// @Produce json
// @Param id path int true "Service ID"
// @Success 200 {object} ServiceActionsResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/services/{id}/actions [get]
func (h *Handler) GetServiceActions(w http.ResponseWriter, r *http.Request) {
	serviceID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	service, err := h.store.GetServiceByID(serviceID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if service == nil {
		respondError(w, http.StatusNotFound, "Service not found")
		return
	}

	integration, err := h.buildConfiguredIntegrationForService(service)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	actions := integration.GetActions()
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"actions": actions,
		"count":   len(actions),
	})
}

// ExecuteServiceAction handles POST /api/services/{id}/actions
// @Summary Execute an action for a service
// @Description Execute one integration action using service configuration and credentials
// @Tags Integrations
// @Accept json
// @Produce json
// @Param id path int true "Service ID"
// @Param action body ExecuteActionRequest true "Action execution request"
// @Success 200 {object} integrations.ActionResult
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/services/{id}/actions [post]
func (h *Handler) ExecuteServiceAction(w http.ResponseWriter, r *http.Request) {
	serviceID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	service, err := h.store.GetServiceByID(serviceID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if service == nil {
		respondError(w, http.StatusNotFound, "Service not found")
		return
	}

	var req ExecuteActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if strings.TrimSpace(req.ActionID) == "" {
		respondError(w, http.StatusBadRequest, "action_id is required")
		return
	}
	if req.Params == nil {
		req.Params = map[string]interface{}{}
	}

	integration, err := h.buildConfiguredIntegrationForService(service)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	result, err := integration.ExecuteAction(r.Context(), req.ActionID, req.Params)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if result == nil {
		respondError(w, http.StatusInternalServerError, "action execution returned no result")
		return
	}

	respondJSON(w, http.StatusOK, result)
}
