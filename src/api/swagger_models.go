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

// AISuggestionsResponse represents the response for AI suggestions
// @Description AI-generated suggestions for workflow optimization
type AISuggestionsResponse struct {
	Suggestion     string   `json:"suggestion" example:"Based on your recent activity, I suggest reviewing pending pull requests"`
	Details        []string `json:"details" example:"[\"Review PR #123 (85% confidence)\", \"Update documentation (70% confidence)\"]"`
	EventsAnalyzed int      `json:"events_analyzed" example:"5"`
	Timestamp      string   `json:"timestamp" example:"2024-01-01T00:00:00Z"`
}

// IntegrationSchemasResponse represents the response for integration schemas
// @Description Available integration configuration schemas
type IntegrationSchemasResponse struct {
	Schemas []integrations.IntegrationSchema `json:"schemas"`
	Count   int                              `json:"count" example:"5"`
}

// ServicesResponse represents the response for integration services
// @Description List of registered integration services
type ServicesResponse struct {
	Services []map[string]interface{} `json:"services"`
	Count    int                      `json:"count" example:"3"`
}

// ServiceRegistrationRequest represents the request body for service registration
// @Description Service registration data
type ServiceRegistrationRequest struct {
	Type          string                 `json:"type" example:"github"`
	Name          string                 `json:"name" example:"My GitHub Integration"`
	Description   string                 `json:"description" example:"GitHub integration for my organization"`
	Endpoint      string                 `json:"endpoint" example:"https://api.github.com"`
	Active        bool                   `json:"active" example:"true"`
	Configuration map[string]interface{} `json:"configuration" example:"{\"organization\": \"myorg\"}"`
	Credentials   map[string]string      `json:"credentials" example:"{\"token\": \"ghp_xxx\"}"`
}

// ServiceUpdateRequest represents the request body for service updates
// @Description Service update data
type ServiceUpdateRequest struct {
	Name          string                 `json:"name,omitempty" example:"Updated GitHub Integration"`
	Description   string                 `json:"description,omitempty" example:"Updated description"`
	Endpoint      string                 `json:"endpoint,omitempty" example:"https://api.github.com"`
	Active        *bool                  `json:"active,omitempty" example:"true"`
	Configuration map[string]interface{} `json:"configuration,omitempty" example:"{\"organization\": \"myorg\"}"`
	Credentials   map[string]string      `json:"credentials,omitempty" example:"{\"token\": \"ghp_xxx\"}"`
}

// CompletionResponseSwagger represents the Swagger response for AI completion
// @Description AI completion response
type CompletionResponseSwagger struct {
	ID      string     `json:"id" example:"ollama-1234567890"`
	Model   string     `json:"model" example:"llama3.2:3b"`
	Content string     `json:"content" example:"Here's a suggested action for your pull request..."`
	Usage   TokenUsage `json:"usage"`
	Latency int64      `json:"latency" example:"1500"` // Duration in milliseconds
}

// TokenUsage represents token consumption
// @Description Token usage information
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens" example:"50"`
	CompletionTokens int `json:"completion_tokens" example:"25"`
	TotalTokens      int `json:"total_tokens" example:"75"`
}

// EventProcessingResultSwagger represents the Swagger response for event processing
// @Description Result of processing an event with AI
type EventProcessingResultSwagger struct {
	Event       interface{} `json:"event"`                  // ai.Event
	Suggestions interface{} `json:"suggestions"`            // []ai.ActionSuggestion
	Latency     int64       `json:"latency" example:"1200"` // Duration in milliseconds
	ProcessedAt string      `json:"processed_at" example:"2024-01-01T00:00:00Z"`
}

// BatchSuggestionsResponseSwagger represents the Swagger response for batch suggestions
// @Description Batch processing results for multiple events
type BatchSuggestionsResponseSwagger struct {
	Results   []EventProcessingResultSwagger `json:"results"`
	Count     int                            `json:"count" example:"3"`
	Timestamp string                         `json:"timestamp" example:"2024-01-01T00:00:00Z"`
}

// Integration Settings Types

// IntegrationSettingsResponse represents the response for integration settings endpoints
// @Description Integration settings for a specific service
type IntegrationSettingsResponse struct {
	ID              int64                  `json:"id" example:"1"`
	ServiceID       int64                  `json:"service_id" example:"1"`
	FetchInterval   string                 `json:"fetch_interval" example:"2h"`
	Enabled         bool                   `json:"enabled" example:"true"`
	CustomSettings  map[string]interface{} `json:"custom_settings"`
	LastFetchTime   *string                `json:"last_fetch_time,omitempty" example:"2024-01-01T00:00:00Z"`
	LastFetchStatus string                 `json:"last_fetch_status" example:"success"`
	LastFetchError  string                 `json:"last_fetch_error,omitempty"`
	CreatedAt       string                 `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt       string                 `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// IntegrationSettingsCreateRequest represents the request for creating integration settings
// @Description Request body for creating integration settings
type IntegrationSettingsCreateRequest struct {
	FetchInterval  string                 `json:"fetch_interval" example:"2h"`
	Enabled        bool                   `json:"enabled" example:"true"`
	CustomSettings map[string]interface{} `json:"custom_settings,omitempty"`
}

// IntegrationSettingsUpdateRequest represents the request for updating integration settings
// @Description Request body for updating integration settings
type IntegrationSettingsUpdateRequest struct {
	FetchInterval  *string                `json:"fetch_interval,omitempty" example:"2h"`
	Enabled        *bool                  `json:"enabled,omitempty" example:"true"`
	CustomSettings map[string]interface{} `json:"custom_settings,omitempty"`
}

// AllIntegrationSettingsResponse represents the response for all integration settings
// @Description List of all integration settings
type AllIntegrationSettingsResponse struct {
	Data  []IntegrationSettingsResponse `json:"data"`
	Count int                           `json:"count" example:"5"`
}

// ServiceActionsResponse represents the response for listing service actions
// @Description Available actions for a specific configured service
type ServiceActionsResponse struct {
	Actions []integrations.IntegrationAction `json:"actions"`
	Count   int                              `json:"count" example:"4"`
}

// ExecuteActionRequest represents the request for executing an integration action
// @Description Action execution payload with action id and arbitrary params
type ExecuteActionRequest struct {
	ActionID string                 `json:"action_id" example:"comment_on_pr"`
	Params   map[string]interface{} `json:"params,omitempty"`
}
