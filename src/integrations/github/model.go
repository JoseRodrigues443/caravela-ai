
// Comment represents a comment in any system
type Comment struct {
	ID        string    `json:"id"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PipelineStatus represents the status of a CI/CD pipeline
type PipelineStatus struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"` // "success", "failure", "running", "pending", etc.
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Notification represents a notification from any system
type Notification struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"` // "mention", "review_request", "comment", etc.
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Source      string    `json:"source"` // Origin of the notification (repo, channel, etc.)
	URL         string    `json:"url"`
	Unread      bool      `json:"unread"`
	CreatedAt   time.Time `json:"created_at"`
}

// RepositoryIntegration defines methods for repository-based integrations like GitHub and GitLab
type RepositoryIntegration interface {
	Integration
	
	// GetPullRequests retrieves pull requests/merge requests created by the user
	// Returns a list of pull requests with their details
	GetPullRequests(ctx context.Context, options map[string]interface{}) ([]PullRequest, error)
	
	// GetPullRequestDetails gets detailed information about a specific pull request
	// Returns a single pull request with all its details
	GetPullRequestDetails(ctx context.Context, id string) (*PullRequestDetail, error)
	
	// GetNotifications retrieves notifications for the user
	// Returns a list of notifications
	GetNotifications(ctx context.Context, options map[string]interface{}) ([]Notification, error)
}

// PullRequest represents a pull request or merge request in a repository system
type PullRequest struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Status      string    `json:"status"` // "open", "closed", "merged"
	Author      string    `json:"author"`
	Repository  string    `json:"repository"`
	Branch      string    `json:"branch"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PullRequestDetail contains detailed information about a pull request
type PullRequestDetail struct {
	PullRequest
	ReviewStatus   string          `json:"review_status"` // "approved", "changes_requested", "pending"
	Comments       []Comment       `json:"comments"`
	PipelineStatus *PipelineStatus `json:"pipeline_status,omitempty"`
	Reviewers      []string        `json:"reviewers"`
	Labels         []string        `json:"labels"`
}

// MessageIntegration defines methods for message-based integrations like Slack
type MessageIntegration interface {
	Integration
	
	// GetDirectMessages retrieves direct messages sent to the user
	// Returns a list of messages
	GetDirectMessages(ctx context.Context, options map[string]interface{}) ([]Message, error)
	
	// GetChannelMessages retrieves messages from specified channels
	// Returns a map of channel name to messages
	GetChannelMessages(ctx context.Context, channels []string, options map[string]interface{}) (map[string][]Message, error)
	
	// GetMentions retrieves messages where the user was mentioned
	// Returns a list of messages
	GetMentions(ctx context.Context, options map[string]interface{}) ([]Message, error)
}

// Message represents a message in a messaging system
type Message struct {
	ID        string    `json:"id"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	Channel   string    `json:"channel"` // Channel or DM identifier
	URL       string    `json:"url"`     // Link to the message
	Unread    bool      `json:"unread"`
	CreatedAt time.Time `json:"created_at"`
}

// TicketIntegration defines methods for ticket-based integrations like Jira
type TicketIntegration interface {
	Integration
	
	// GetAssignedTickets retrieves tickets assigned to the user
	// Returns a list of tickets
	GetAssignedTickets(ctx context.Context, options map[string]interface{}) ([]Ticket, error)
	
	// GetFilteredTickets retrieves tickets matching specific filters
	// Returns a list of tickets
	GetFilteredTickets(ctx context.Context, filter map[string]interface{}) ([]Ticket, error)
}

// Ticket represents a ticket in a ticket system
type Ticket struct {
	ID          string            `json:"id"`
	Key         string            `json:"key"`         // Human-readable identifier
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      string            `json:"status"`
	Priority    string            `json:"priority"`
	Assignee    string            `json:"assignee"`
	Reporter    string            `json:"reporter"`
	Project     string            `json:"project"`
	URL         string            `json:"url"`
	Labels      []string          `json:"labels"`
	Fields      map[string]string `json:"fields"` // Custom fields
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	DueDate     *time.Time        `json:"due_date,omitempty"`
}

// Registry manages the available integrations
type Registry interface {
	// RegisterIntegration adds a new integration to the registry
	RegisterIntegration(integration Integration) error
	
	// GetIntegration retrieves an integration by name
	GetIntegration(name string) (Integration, error)
	
	// GetAllIntegrations returns all registered integrations
	GetAllIntegrations() []Integration
	
	// GetIntegrationsByType returns all integrations of a specific type
	GetIntegrationsByType(typeName string) []Integration
}