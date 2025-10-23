package api

import (
	"caravela-ai/src/core/database"
	"caravela-ai/src/integrations"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"time"
)

// Handler holds dependencies for API handlers
type Handler struct {
	repo  *database.Repository
	store database.DataStore
}

// NewHandler creates a new API handler
func NewHandler(repo *database.Repository, store database.DataStore) *Handler {
	return &Handler{repo: repo, store: store}
}

// Response helpers
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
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
// @Description Get AI-generated suggestions for workflow optimization
// @Tags AI
// @Accept json
// @Produce json
// @Success 200 {object} AISuggestionsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/ai/suggestions [get]
func (h *Handler) GetAISuggestions(w http.ResponseWriter, r *http.Request) {
	// For now, return a placeholder response
	// Future: Implement actual AI logic to analyze user data and provide personalized suggestions
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"suggestion": "we sugest you work more",
		"timestamp":  time.Now().Format(time.RFC3339),
	})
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

	// Get all registered integration types
	integrationTypes := []string{"github", "slack", "jira"}

	for _, integrationType := range integrationTypes {
		integrationType := integrations.GetIntegrationByName(integrationType)
		if integrationType == nil {
			continue
		}

		// Create a new instance of the integration
		integration, ok := reflect.New(integrationType).Interface().(integrations.Integration)
		if !ok {
			continue
		}

		schema := integration.GetSchema()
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

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"services": services,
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

// ServiceRegistrationRequest represents the request body for service registration
type ServiceRegistrationRequest struct {
	Type          string                 `json:"type"`
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	Endpoint      string                 `json:"endpoint"`
	Active        bool                   `json:"active"`
	Configuration map[string]interface{} `json:"configuration"`
	Credentials   map[string]string      `json:"credentials"`
}
