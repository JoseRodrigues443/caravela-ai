package api

import "caravela-ai/src/integrations"

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Data   interface{} `json:"data"`
	Limit  int         `json:"limit"`
	Offset int         `json:"offset"`
	Count  int         `json:"count"`
}

// IssuesResponse represents the response for GET /api/issues
// @Description Paginated list of issues from all integrated services
type IssuesResponse struct {
	Data   []integrations.GenericIssue `json:"data"`
	Limit  int                         `json:"limit"`
	Offset int                         `json:"offset"`
	Count  int                         `json:"count"`
}

// PullRequestsResponse represents the response for GET /api/pull-requests
// @Description Paginated list of pull requests from all integrated services
type PullRequestsResponse struct {
	Data   []integrations.GenericPullRequest `json:"data"`
	Limit  int                               `json:"limit"`
	Offset int                               `json:"offset"`
	Count  int                               `json:"count"`
}

// WorkItemsResponse represents the response for GET /api/work-items
// @Description Paginated list of work items from all integrated services
type WorkItemsResponse struct {
	Data   []integrations.GenericWorkItem `json:"data"`
	Limit  int                            `json:"limit"`
	Offset int                            `json:"offset"`
	Count  int                            `json:"count"`
}

// NotificationsResponse represents the response for GET /api/notifications
// @Description Paginated list of notifications from all integrated services
type NotificationsResponse struct {
	Data   []integrations.GenericNotification `json:"data"`
	Limit  int                                `json:"limit"`
	Offset int                                `json:"offset"`
	Count  int                                `json:"count"`
}

// MessagesResponse represents the response for GET /api/messages
// @Description Paginated list of messages from all integrated services
type MessagesResponse struct {
	Data   []integrations.GenericMessage `json:"data"`
	Limit  int                           `json:"limit"`
	Offset int                           `json:"offset"`
	Count  int                           `json:"count"`
}

// ChannelsResponse represents the response for GET /api/channels
// @Description Paginated list of channels from all integrated services
type ChannelsResponse struct {
	Data   []integrations.GenericChannel `json:"data"`
	Limit  int                           `json:"limit"`
	Offset int                           `json:"offset"`
	Count  int                           `json:"count"`
}

// StatsResponse represents system statistics
// @Description Statistics about the system data
type StatsResponse struct {
	Issues              int `json:"issues" example:"0"`
	PullRequests        int `json:"pull_requests" example:"0"`
	WorkItems           int `json:"work_items" example:"0"`
	Notifications       int `json:"notifications" example:"0"`
	UnreadNotifications int `json:"unread_notifications" example:"0"`
	Messages            int `json:"messages" example:"0"`
	Channels            int `json:"channels" example:"0"`
	Users               int `json:"users" example:"0"`
}

// HealthResponse represents the health check response
// @Description Health status of the API
type HealthResponse struct {
	Status string `json:"status" example:"healthy"`
}

// ErrorResponse represents an error response
// @Description Error response from the API
type ErrorResponse struct {
	Error string `json:"error" example:"error message"`
}

// AISettingsResponse represents the response for AI settings endpoints
// @Description AI configuration settings
type AISettingsResponse struct {
	ID        int64    `json:"id" example:"1"`
	AllowAI   bool     `json:"allow_ai" example:"true"`
	Blacklist []string `json:"blacklist" example:"[\"github\", \"slack\"]"`
	CreatedAt string   `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt string   `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// AISettingsUpdateRequest represents the request body for AI settings updates
// @Description AI settings update data
type AISettingsUpdateRequest struct {
	AllowAI   *bool    `json:"allow_ai,omitempty" example:"true"`
	Blacklist []string `json:"blacklist,omitempty" example:"[\"github\", \"slack\"]"`
}
