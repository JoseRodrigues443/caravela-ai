package integrations

import (
	"context"
)

// Integration defines the base interface that all integrations must implement
type Integration interface {
	// Base methods
	GetName() string
	Initialize(config map[string]interface{}) error
	Validate() error
	GetType() string
	SetDryRun(dryRun bool)        // Set dry run mode for testing
	GetSchema() IntegrationSchema // Get the configuration schema for this integration

	// Settings and configuration methods
	GetDefaultSettings() IntegrationSettings                // Get default settings including fetch interval
	GetSettingsSchema() IntegrationSettingsSchema           // Get schema for configurable settings
	ValidateSettings(settings map[string]interface{}) error // Validate custom settings

	// Data collection methods
	GetUsers(ctx context.Context) ([]GenericUser, error)
	GetIssues(ctx context.Context) ([]GenericIssue, error)
	GetPullRequests(ctx context.Context) ([]GenericPullRequest, error)
	GetWorkItems(ctx context.Context) ([]GenericWorkItem, error)
	GetNotifications(ctx context.Context) ([]GenericNotification, error)
	GetMessages(ctx context.Context) ([]GenericMessage, error)
	GetChannels(ctx context.Context) ([]GenericChannel, error)

	// Workflow action methods
	GetActions() []IntegrationAction                                                                          // Get list of actions this integration supports
	ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*ActionResult, error) // Execute an action
}

// GenericUser represents a user across different integrations
type GenericUser struct {
	ID          string            `json:"id"`
	Username    string            `json:"username"`
	Email       string            `json:"email,omitempty"`
	DisplayName string            `json:"displayName,omitempty"`
	AvatarURL   string            `json:"avatarUrl,omitempty"`
	Status      string            `json:"status,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// GenericComment represents a comment across different integrations
type GenericComment struct {
	ID        string            `json:"id"`
	Content   string            `json:"content"`
	Author    *GenericUser      `json:"author"`
	CreatedAt string            `json:"createdAt"`
	UpdatedAt string            `json:"updatedAt,omitempty"`
	URL       string            `json:"url,omitempty"`
	Location  *CommentLocation  `json:"location,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// CommentLocation represents where a comment is located (file, line, etc.)
type CommentLocation struct {
	FilePath    string `json:"filePath,omitempty"`
	StartLine   int    `json:"startLine,omitempty"`
	EndLine     int    `json:"endLine,omitempty"`
	StartColumn int    `json:"startColumn,omitempty"`
	EndColumn   int    `json:"endColumn,omitempty"`
}

// GenericNotification represents a notification across different integrations
type GenericNotification struct {
	ID        string            `json:"id"`
	Type      string            `json:"type"`
	Title     string            `json:"title,omitempty"`
	Content   string            `json:"content"`
	CreatedAt string            `json:"createdAt"`
	URL       string            `json:"url,omitempty"`
	IsRead    bool              `json:"isRead"`
	Source    string            `json:"source"` // e.g., "github", "slack", etc.
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// GenericMessage represents a message across different integrations
type GenericMessage struct {
	ID          string            `json:"id"`
	Content     string            `json:"content"`
	Author      *GenericUser      `json:"author"`
	CreatedAt   string            `json:"createdAt"`
	UpdatedAt   string            `json:"updatedAt,omitempty"`
	Channel     string            `json:"channel,omitempty"`
	ThreadID    string            `json:"threadId,omitempty"`
	Source      string            `json:"source,omitempty"` // e.g. "slack", "gmail"; internal/demo uses "caravela"
	Type        string            `json:"type,omitempty"`   // e.g. "message", "email"; internal/demo uses "system"
	Attachments []Attachment      `json:"attachments,omitempty"`
	Reactions   []Reaction        `json:"reactions,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Attachment represents a file or media attachment
type Attachment struct {
	ID       string `json:"id"`
	Type     string `json:"type"` // e.g., "image", "file", "link"
	Title    string `json:"title,omitempty"`
	URL      string `json:"url"`
	MimeType string `json:"mimeType,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

// Reaction represents a reaction to a message or comment
type Reaction struct {
	Emoji     string   `json:"emoji"`
	Count     int      `json:"count"`
	UserIDs   []string `json:"userIds,omitempty"`
	CreatedAt string   `json:"createdAt,omitempty"`
}

// GenericIssue represents an issue across different integrations
type GenericIssue struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      string            `json:"status"`
	Priority    string            `json:"priority,omitempty"`
	Author      *GenericUser      `json:"author"`
	Assignees   []*GenericUser    `json:"assignees,omitempty"`
	Labels      []string          `json:"labels,omitempty"`
	CreatedAt   string            `json:"createdAt"`
	UpdatedAt   string            `json:"updatedAt,omitempty"`
	URL         string            `json:"url,omitempty"`
	Comments    []GenericComment  `json:"comments,omitempty"`
	Source      string            `json:"source"` // e.g., "github", "jira", etc.
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// GenericPullRequest represents a pull/merge request across different integrations
type GenericPullRequest struct {
	ID            string            `json:"id"`
	Title         string            `json:"title"`
	Description   string            `json:"description"`
	Status        string            `json:"status"`
	Author        *GenericUser      `json:"author"`
	Reviewers     []*GenericUser    `json:"reviewers,omitempty"`
	Labels        []string          `json:"labels,omitempty"`
	CreatedAt     string            `json:"createdAt"`
	UpdatedAt     string            `json:"updatedAt,omitempty"`
	URL           string            `json:"url,omitempty"`
	Comments      []GenericComment  `json:"comments,omitempty"`
	Source        string            `json:"source"` // e.g., "github", "gitlab", etc.
	SourceBranch  string            `json:"sourceBranch"`
	TargetBranch  string            `json:"targetBranch"`
	MergeStatus   string            `json:"mergeStatus,omitempty"`
	PipelineState string            `json:"pipelineState,omitempty"`
	Diff          string            `json:"diff,omitempty"` // The full diff/patch for the MR/PR
	Metadata      map[string]string `json:"metadata,omitempty"`
}

// GenericWorkItem represents a generic work item (task, story, etc.) across different integrations
type GenericWorkItem struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"` // e.g., "task", "story", "epic"
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      string            `json:"status"`
	Priority    string            `json:"priority,omitempty"`
	Author      *GenericUser      `json:"author"`
	Assignees   []*GenericUser    `json:"assignees,omitempty"`
	Labels      []string          `json:"labels,omitempty"`
	CreatedAt   string            `json:"createdAt"`
	UpdatedAt   string            `json:"updatedAt,omitempty"`
	DueDate     string            `json:"dueDate,omitempty"`
	URL         string            `json:"url,omitempty"`
	Comments    []GenericComment  `json:"comments,omitempty"`
	Source      string            `json:"source"` // e.g., "jira", "trello", etc.
	ParentID    string            `json:"parentId,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// GenericChannel represents a channel/room across different integrations
type GenericChannel struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	IsPrivate   bool              `json:"isPrivate"`
	Members     []*GenericUser    `json:"members,omitempty"`
	CreatedAt   string            `json:"createdAt"`
	UpdatedAt   string            `json:"updatedAt,omitempty"`
	Source      string            `json:"source"` // e.g., "slack", "discord", etc.
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Standard labels for IntegrationSchema.Category (group integrations in the UI).
const (
	IntegrationCategoryDevelopment   = "Development"
	IntegrationCategoryCommunication = "Communication"
	IntegrationCategoryProjectMgmt   = "Project management"
	IntegrationCategoryAutomation    = "Automation"
	IntegrationCategoryAI            = "AI"
)

// IntegrationSchema defines the configuration schema for an integration
type IntegrationSchema struct {
	Type        string                  `json:"type"`
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	Category    string                  `json:"category"` // UI grouping when many integrations are available
	Icon        string                  `json:"icon,omitempty"`
	Fields      []IntegrationField      `json:"fields"`
	Credentials []IntegrationCredential `json:"credentials"`
	Actions     []IntegrationAction     `json:"actions,omitempty"` // Actions this integration supports
}

// IntegrationField represents a configuration field for an integration
type IntegrationField struct {
	Name        string           `json:"name"`
	Label       string           `json:"label"`
	Type        string           `json:"type"` // "text", "password", "url", "email", "number", "boolean", "select", "multiselect"
	Required    bool             `json:"required"`
	Description string           `json:"description,omitempty"`
	Placeholder string           `json:"placeholder,omitempty"`
	Default     interface{}      `json:"default,omitempty"`
	Options     []FieldOption    `json:"options,omitempty"` // For select/multiselect fields
	Validation  *FieldValidation `json:"validation,omitempty"`
}

// IntegrationCredential represents a credential field for an integration
type IntegrationCredential struct {
	Name        string           `json:"name"`
	Label       string           `json:"label"`
	Type        string           `json:"type"` // "password", "token", "key", "secret"
	Required    bool             `json:"required"`
	Description string           `json:"description,omitempty"`
	Placeholder string           `json:"placeholder,omitempty"`
	Validation  *FieldValidation `json:"validation,omitempty"`
}

// FieldOption represents an option for select/multiselect fields
type FieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// FieldValidation represents validation rules for a field
type FieldValidation struct {
	MinLength    int    `json:"minLength,omitempty"`
	MaxLength    int    `json:"maxLength,omitempty"`
	Pattern      string `json:"pattern,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
}

// IntegrationSettings represents the configurable settings for an integration
type IntegrationSettings struct {
	FetchInterval   string                 `json:"fetchInterval"`             // e.g., "2h", "1h", "30m", "1d"
	Enabled         bool                   `json:"enabled"`                   // Whether automatic fetching is enabled
	CustomSettings  map[string]interface{} `json:"customSettings"`            // Integration-specific settings
	LastFetchTime   *string                `json:"lastFetchTime,omitempty"`   // ISO timestamp of last fetch
	LastFetchStatus string                 `json:"lastFetchStatus,omitempty"` // "success", "error", "running"
	LastFetchError  string                 `json:"lastFetchError,omitempty"`  // Error message if last fetch failed
}

// IntegrationSettingsSchema defines the schema for configurable integration settings
type IntegrationSettingsSchema struct {
	DefaultFetchInterval string                     `json:"defaultFetchInterval"` // Default interval for this integration type
	FetchIntervalOptions []FetchIntervalOption      `json:"fetchIntervalOptions"` // Available fetch interval options
	CustomFields         []IntegrationSettingsField `json:"customFields"`         // Integration-specific configuration fields
}

// FetchIntervalOption represents available fetch interval choices
type FetchIntervalOption struct {
	Value string `json:"value"` // e.g., "30m", "1h", "2h", "6h", "12h", "24h"
	Label string `json:"label"` // e.g., "Every 30 minutes", "Every hour", "Every 2 hours"
}

// IntegrationSettingsField represents a configurable setting field for an integration
type IntegrationSettingsField struct {
	Name        string           `json:"name"`
	Label       string           `json:"label"`
	Type        string           `json:"type"` // "text", "password", "url", "email", "number", "boolean", "select", "multiselect"
	Required    bool             `json:"required"`
	Description string           `json:"description,omitempty"`
	Placeholder string           `json:"placeholder,omitempty"`
	Default     interface{}      `json:"default,omitempty"`
	Options     []FieldOption    `json:"options,omitempty"` // For select/multiselect fields
	Validation  *FieldValidation `json:"validation,omitempty"`
}

// IntegrationAction represents an action that an integration can perform
type IntegrationAction struct {
	ID          string            `json:"id"`          // Unique action identifier (e.g., "create_issue", "send_message")
	Name        string            `json:"name"`        // Display name (e.g., "Create Issue")
	Description string            `json:"description"` // Description of what this action does
	Category    string            `json:"category"`    // Category: "create", "update", "notify", "custom", etc.
	EntityTypes []string          `json:"entityTypes"` // Entity types this action can work with: "GenericIssue", "GenericMessage", "GenericNotification", etc.
	Parameters  []ActionParameter `json:"parameters"`  // Parameters required/optional for this action
}

// ActionParameter represents a parameter for an action
type ActionParameter struct {
	Name        string           `json:"name"`
	Label       string           `json:"label"`
	Type        string           `json:"type"` // "text", "textarea", "number", "boolean", "select", "multiselect", "json"
	Required    bool             `json:"required"`
	Description string           `json:"description,omitempty"`
	Placeholder string           `json:"placeholder,omitempty"`
	Default     interface{}      `json:"default,omitempty"`
	Options     []FieldOption    `json:"options,omitempty"` // For select/multiselect fields
	Validation  *FieldValidation `json:"validation,omitempty"`
}

// ActionResult represents the result of executing an action
type ActionResult struct {
	Success   bool                   `json:"success"`
	Message   string                 `json:"message,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`      // Action-specific result data
	Error     string                 `json:"error,omitempty"`     // Error message if success is false
	EntityID  string                 `json:"entityId,omitempty"`  // ID of created/updated entity if applicable
	EntityURL string                 `json:"entityUrl,omitempty"` // URL of created/updated entity if applicable
}

// NormalizeMessageForStorage sets source/type for persisted messages.
// Internal demo data (metadata fake) uses source "caravela" and type "system".
// Integration-backed messages use integrationSource when Source is empty (e.g. "slack", "gmail").
func NormalizeMessageForStorage(msg *GenericMessage, integrationSource string) {
	if msg == nil {
		return
	}
	isFake := msg.Metadata != nil && msg.Metadata["fake"] == "true"
	if isFake {
		if msg.Source == "" {
			msg.Source = "caravela"
		}
		if msg.Type == "" {
			msg.Type = "system"
		}
		return
	}
	if integrationSource == "" {
		return
	}
	if msg.Source == "" {
		msg.Source = integrationSource
	}
	if msg.Type == "" {
		msg.Type = "message"
	}
}
