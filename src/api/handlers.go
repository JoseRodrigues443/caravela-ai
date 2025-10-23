package api

import (
	"caravela-ai/src/core/database"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// Handler holds dependencies for API handlers
type Handler struct {
	repo *database.Repository
}

// NewHandler creates a new API handler
func NewHandler(repo *database.Repository) *Handler {
	return &Handler{repo: repo}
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
