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
	SetDryRun(dryRun bool) // Set dry run mode for testing

	// Data collection methods
	GetUsers(ctx context.Context) ([]GenericUser, error)
	GetIssues(ctx context.Context) ([]GenericIssue, error)
	GetPullRequests(ctx context.Context) ([]GenericPullRequest, error)
	GetWorkItems(ctx context.Context) ([]GenericWorkItem, error)
	GetNotifications(ctx context.Context) ([]GenericNotification, error)
	GetMessages(ctx context.Context) ([]GenericMessage, error)
	GetChannels(ctx context.Context) ([]GenericChannel, error)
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
