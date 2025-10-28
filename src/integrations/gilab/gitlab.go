package integrations

import (
	"caravela-ai/src/integrations"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/machinebox/graphql"
)

// GitLabIntegration implements the Integration interface for GitLab
type GitLabIntegration struct {
	Name        string
	Token       string
	Username    string
	Groups      []string
	Projects    []string
	client      *graphql.Client
	initialized bool
	dryRun      bool
}

// GitLabMergeRequest represents a GitLab merge request
type GitLabMergeRequest struct {
	ID            string    `json:"id"`
	IID           int       `json:"iid"`
	Title         string    `json:"title"`
	WebURL        string    `json:"webUrl"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	Project       string    `json:"project"`
	Author        string    `json:"author"`
	ReviewState   string    `json:"reviewState"`
	MergeStatus   string    `json:"mergeStatus"`
	PipelineState string    `json:"pipelineState"`
	Comments      []Comment `json:"comments"`
	Discussions   []Comment `json:"discussions"`
}

// Comment represents a comment on GitLab
type Comment struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
	Author    string    `json:"author"`
	URL       string    `json:"url"`
	Path      string    `json:"path,omitempty"`
	Line      int       `json:"line,omitempty"`
}

// Diff represents a code difference
type Diff struct {
	FilePath    string `json:"filePath"`
	Patch       string `json:"patch"`
	Additions   int    `json:"additions"`
	Deletions   int    `json:"deletions"`
	ChangedFile string `json:"changedFile"`
}

// Issue represents a GitLab issue
type Issue struct {
	ID        string    `json:"id"`
	IID       int       `json:"iid"`
	Title     string    `json:"title"`
	Body      string    `json:"description"`
	WebURL    string    `json:"webUrl"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Project   string    `json:"project"`
	Labels    []string  `json:"labels"`
}

// SecurityAlert represents a GitLab security alert
type SecurityAlert struct {
	ID          string    `json:"id"`
	CreatedAt   time.Time `json:"createdAt"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Project     string    `json:"project"`
}

// GitLabIssue represents an issue in GitLab
type GitLabIssue struct {
	ID          string
	IID         int
	Title       string
	Description string
	State       string
	CreatedAt   string
	UpdatedAt   string
	WebURL      string
	Labels      []string
	Project     string
}

// GitLabNotification represents a notification in GitLab
type GitLabNotification struct {
	ID        string
	Title     string
	Message   string
	CreatedAt string
	URL       string
}

// GetName returns the name of the GitLab integration
func (g *GitLabIntegration) GetName() string {
	return g.Name
}

// Initialize sets up the GitLab integration with the necessary configuration
func (g *GitLabIntegration) Initialize(config map[string]interface{}) error {
	if token, ok := config["token"].(string); ok {
		g.Token = token
	} else {
		return errors.New("GitLab token is required")
	}

	if username, ok := config["username"].(string); ok {
		g.Username = username
	} else {
		return errors.New("GitLab username is required")
	}

	if groups, ok := config["groups"].([]string); ok {
		g.Groups = groups
	}

	if projects, ok := config["projects"].([]string); ok {
		g.Projects = projects
	}

	// Create an HTTP client with authorization transport
	httpClient := &http.Client{
		Transport: g.createTransport(),
	}

	// Initialize the GraphQL client with GitLab's endpoint
	client := graphql.NewClient("https://gitlab.com/api/graphql", graphql.WithHTTPClient(httpClient))
	g.client = client
	g.initialized = true

	return nil
}

// Validate checks if the GitLab integration is properly configured
func (g *GitLabIntegration) Validate() error {
	if !g.initialized {
		return errors.New("integration not initialized")
	}

	if g.Token == "" {
		return errors.New("GitLab token is required")
	}

	if g.Username == "" {
		return errors.New("GitLab username is required")
	}

	return nil
}

// GetType returns the type of the integration
func (g *GitLabIntegration) GetType() string {
	return "gitlab"
}

// createTransport creates an HTTP transport with authentication for GitLab API
type authTransport struct {
	token     string
	transport http.RoundTripper
}

func (g *GitLabIntegration) createTransport() http.RoundTripper {
	return &authTransport{
		token:     g.Token,
		transport: http.DefaultTransport,
	}
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.transport.RoundTrip(req)
}

// GetMergeRequestsNeedingReview fetches MRs that need the user's review
func (g *GitLabIntegration) GetMergeRequestsNeedingReview(ctx context.Context) ([]GitLabMergeRequest, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	query := `
	query {
		currentUser {
			reviewRequestedMergeRequests(state: opened, first: 100) {
				nodes {
					id
					iid
					title
					webUrl
					createdAt
					updatedAt
					project {
						fullPath
					}
					author {
						username
					}
					reviewState
					mergeStatus
					pipelines(first: 1) {
						nodes {
							status
						}
					}
				}
			}
		}
	}
	`

	req := graphql.NewRequest(query)

	var response struct {
		CurrentUser struct {
			ReviewRequestedMergeRequests struct {
				Nodes []struct {
					ID        string `json:"id"`
					IID       int    `json:"iid"`
					Title     string `json:"title"`
					WebURL    string `json:"webUrl"`
					CreatedAt string `json:"createdAt"`
					UpdatedAt string `json:"updatedAt"`
					Project   struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Author struct {
						Username string `json:"username"`
					} `json:"author"`
					ReviewState string `json:"reviewState"`
					MergeStatus string `json:"mergeStatus"`
					Pipelines   struct {
						Nodes []struct {
							Status string `json:"status"`
						} `json:"nodes"`
					} `json:"pipelines"`
				} `json:"nodes"`
			} `json:"reviewRequestedMergeRequests"`
		} `json:"currentUser"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	mrs := make([]GitLabMergeRequest, 0)
	for _, node := range response.CurrentUser.ReviewRequestedMergeRequests.Nodes {
		createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, node.UpdatedAt)

		pipelineState := "UNKNOWN"
		if len(node.Pipelines.Nodes) > 0 {
			pipelineState = node.Pipelines.Nodes[0].Status
		}

		mrs = append(mrs, GitLabMergeRequest{
			ID:            node.ID,
			IID:           node.IID,
			Title:         node.Title,
			WebURL:        node.WebURL,
			CreatedAt:     createdAt,
			UpdatedAt:     updatedAt,
			Project:       node.Project.FullPath,
			Author:        node.Author.Username,
			ReviewState:   node.ReviewState,
			MergeStatus:   node.MergeStatus,
			PipelineState: pipelineState,
		})
	}

	return mrs, nil
}

// GetUserMergeRequests fetches MRs created by the user
func (g *GitLabIntegration) GetUserMergeRequests(ctx context.Context) ([]GitLabMergeRequest, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	query := `
	query($username: String!) {
		user(username: $username) {
			authoredMergeRequests(state: opened, first: 100) {
				nodes {
					id
					iid
					title
					webUrl
					createdAt
					updatedAt
					project {
						fullPath
					}
					author {
						username
					}
					reviewState
					mergeStatus
					pipelines(first: 1) {
						nodes {
							status
						}
					}
				}
			}
		}
	}
	`

	req := graphql.NewRequest(query)
	req.Var("username", g.Username)

	var response struct {
		User struct {
			AuthoredMergeRequests struct {
				Nodes []struct {
					ID        string `json:"id"`
					IID       int    `json:"iid"`
					Title     string `json:"title"`
					WebURL    string `json:"webUrl"`
					CreatedAt string `json:"createdAt"`
					UpdatedAt string `json:"updatedAt"`
					Project   struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Author struct {
						Username string `json:"username"`
					} `json:"author"`
					ReviewState string `json:"reviewState"`
					MergeStatus string `json:"mergeStatus"`
					Pipelines   struct {
						Nodes []struct {
							Status string `json:"status"`
						} `json:"nodes"`
					} `json:"pipelines"`
				} `json:"nodes"`
			} `json:"authoredMergeRequests"`
		} `json:"user"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	mrs := make([]GitLabMergeRequest, 0)
	for _, node := range response.User.AuthoredMergeRequests.Nodes {
		createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, node.UpdatedAt)

		pipelineState := "UNKNOWN"
		if len(node.Pipelines.Nodes) > 0 {
			pipelineState = node.Pipelines.Nodes[0].Status
		}

		mrs = append(mrs, GitLabMergeRequest{
			ID:            node.ID,
			IID:           node.IID,
			Title:         node.Title,
			WebURL:        node.WebURL,
			CreatedAt:     createdAt,
			UpdatedAt:     updatedAt,
			Project:       node.Project.FullPath,
			Author:        node.Author.Username,
			ReviewState:   node.ReviewState,
			MergeStatus:   node.MergeStatus,
			PipelineState: pipelineState,
		})
	}

	return mrs, nil
}

// GetMergeRequestComments fetches comments on MRs relevant to the user
func (g *GitLabIntegration) GetMergeRequestComments(ctx context.Context, mrIID int, project string) ([]Comment, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	query := `
	query($fullPath: ID!, $iid: String!) {
		project(fullPath: $fullPath) {
			mergeRequest(iid: $iid) {
				discussions(first: 100) {
					nodes {
						notes(first: 100) {
							nodes {
								id
								body
								createdAt
								author {
									username
								}
								url: webUrl
								position {
									filePath
									newLine
								}
							}
						}
					}
				}
			}
		}
	}
	`

	req := graphql.NewRequest(query)
	req.Var("fullPath", project)
	req.Var("iid", fmt.Sprintf("%d", mrIID))

	var response struct {
		Project struct {
			MergeRequest struct {
				Discussions struct {
					Nodes []struct {
						Notes struct {
							Nodes []struct {
								ID        string `json:"id"`
								Body      string `json:"body"`
								CreatedAt string `json:"createdAt"`
								Author    struct {
									Username string `json:"username"`
								} `json:"author"`
								URL      string `json:"url"`
								Position struct {
									FilePath string `json:"filePath"`
									NewLine  int    `json:"newLine"`
								} `json:"position"`
							} `json:"nodes"`
						} `json:"notes"`
					} `json:"nodes"`
				} `json:"discussions"`
			} `json:"mergeRequest"`
		} `json:"project"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	var comments []Comment
	for _, discussion := range response.Project.MergeRequest.Discussions.Nodes {
		for _, note := range discussion.Notes.Nodes {
			createdAt, _ := time.Parse(time.RFC3339, note.CreatedAt)

			comments = append(comments, Comment{
				ID:        note.ID,
				Body:      note.Body,
				CreatedAt: createdAt,
				Author:    note.Author.Username,
				URL:       note.URL,
				Path:      note.Position.FilePath,
				Line:      note.Position.NewLine,
			})
		}
	}

	return comments, nil
}

// GetPipelineStatus fetches the status of CI/CD pipelines for an MR
func (g *GitLabIntegration) GetPipelineStatus(ctx context.Context, mrIID int, project string) (string, error) {
	if err := g.Validate(); err != nil {
		return "", err
	}

	query := `
	query($fullPath: ID!, $iid: String!) {
		project(fullPath: $fullPath) {
			mergeRequest(iid: $iid) {
				pipelines(first: 1) {
					nodes {
						status
					}
				}
			}
		}
	}
	`

	req := graphql.NewRequest(query)
	req.Var("fullPath", project)
	req.Var("iid", fmt.Sprintf("%d", mrIID))

	var response struct {
		Project struct {
			MergeRequest struct {
				Pipelines struct {
					Nodes []struct {
						Status string `json:"status"`
					} `json:"nodes"`
				} `json:"pipelines"`
			} `json:"mergeRequest"`
		} `json:"project"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return "", fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	if len(response.Project.MergeRequest.Pipelines.Nodes) == 0 {
		return "NO_PIPELINE", nil
	}

	return response.Project.MergeRequest.Pipelines.Nodes[0].Status, nil
}

// GetAssignedIssues fetches open issues assigned to the user
func (g *GitLabIntegration) GetAssignedIssues(ctx context.Context) ([]Issue, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	query := `
	query($username: String!) {
		user(username: $username) {
			assignedIssues(state: opened, first: 100) {
				nodes {
					id
					iid
					title
					description
					webUrl
					createdAt
					updatedAt
					project {
						fullPath
					}
					labels {
						nodes {
							title
						}
					}
				}
			}
		}
	}
	`

	req := graphql.NewRequest(query)
	req.Var("username", g.Username)

	var response struct {
		User struct {
			AssignedIssues struct {
				Nodes []struct {
					ID          string `json:"id"`
					IID         int    `json:"iid"`
					Title       string `json:"title"`
					Description string `json:"description"`
					WebURL      string `json:"webUrl"`
					CreatedAt   string `json:"createdAt"`
					UpdatedAt   string `json:"updatedAt"`
					Project     struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Labels struct {
						Nodes []struct {
							Title string `json:"title"`
						} `json:"nodes"`
					} `json:"labels"`
				} `json:"nodes"`
			} `json:"assignedIssues"`
		} `json:"user"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	issues := make([]Issue, 0)
	for _, node := range response.User.AssignedIssues.Nodes {
		createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, node.UpdatedAt)

		labels := make([]string, 0)
		for _, label := range node.Labels.Nodes {
			labels = append(labels, label.Title)
		}

		issues = append(issues, Issue{
			ID:        node.ID,
			IID:       node.IID,
			Title:     node.Title,
			Body:      node.Description,
			WebURL:    node.WebURL,
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
			Project:   node.Project.FullPath,
			Labels:    labels,
		})
	}

	return issues, nil
}

// GetMentions fetches comments that mention the user
func (g *GitLabIntegration) GetMentions(ctx context.Context) ([]Comment, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	query := `
	query($username: String!) {
		user(username: $username) {
			mentions(first: 100) {
				nodes {
					id
					body
					createdAt
					author {
						username
					}
					url: webUrl
				}
			}
		}
	}
	`

	req := graphql.NewRequest(query)
	req.Var("username", g.Username)

	var response struct {
		User struct {
			Mentions struct {
				Nodes []struct {
					ID        string `json:"id"`
					Body      string `json:"body"`
					CreatedAt string `json:"createdAt"`
					Author    struct {
						Username string `json:"username"`
					} `json:"author"`
					URL string `json:"url"`
				} `json:"nodes"`
			} `json:"mentions"`
		} `json:"user"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	var comments []Comment
	for _, node := range response.User.Mentions.Nodes {
		createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)

		comments = append(comments, Comment{
			ID:        node.ID,
			Body:      node.Body,
			CreatedAt: createdAt,
			Author:    node.Author.Username,
			URL:       node.URL,
		})
	}

	return comments, nil
}

// GetSecurityAlerts fetches security alerts for projects
func (g *GitLabIntegration) GetSecurityAlerts(ctx context.Context) ([]SecurityAlert, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	if len(g.Projects) == 0 {
		return nil, errors.New("no projects configured")
	}

	alerts := []SecurityAlert{}

	for _, projectPath := range g.Projects {
		query := `
		query($fullPath: ID!) {
			project(fullPath: $fullPath) {
				vulnerabilityFindings(first: 100) {
					nodes {
						id
						createdAt
						severity
						description
						project {
							fullPath
						}
					}
				}
			}
		}
		`

		req := graphql.NewRequest(query)
		req.Var("fullPath", projectPath)

		var response struct {
			Project struct {
				VulnerabilityFindings struct {
					Nodes []struct {
						ID          string `json:"id"`
						CreatedAt   string `json:"createdAt"`
						Severity    string `json:"severity"`
						Description string `json:"description"`
						Project     struct {
							FullPath string `json:"fullPath"`
						} `json:"project"`
					} `json:"nodes"`
				} `json:"vulnerabilityFindings"`
			} `json:"project"`
		}

		if err := g.client.Run(ctx, req, &response); err != nil {
			continue
		}

		for _, node := range response.Project.VulnerabilityFindings.Nodes {
			createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)

			alerts = append(alerts, SecurityAlert{
				ID:          node.ID,
				CreatedAt:   createdAt,
				Severity:    node.Severity,
				Description: node.Description,
				URL:         fmt.Sprintf("https://gitlab.com/%s/-/security/vulnerability_findings", projectPath),
				Project:     node.Project.FullPath,
			})
		}
	}

	return alerts, nil
}

// Interface implementations

// GetUsers implements the Integration interface
func (g *GitLabIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	// GitLab doesn't have a direct equivalent to GitHub users in the same way
	// This would typically fetch project members or group members
	return []integrations.GenericUser{}, nil
}

// GetIssues implements the Integration interface
func (g *GitLabIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	issues, err := g.GetAssignedIssues(ctx)
	if err != nil {
		return nil, err
	}

	// Convert to generic issues
	result := make([]integrations.GenericIssue, len(issues))
	for i, issue := range issues {
		// Convert Issue to GitLabIssue for the mapper
		gitlabIssue := GitLabIssue{
			ID:          issue.ID,
			IID:         issue.IID,
			Title:       issue.Title,
			Description: issue.Body,
			State:       "opened", // Default state since Issue doesn't have State
			CreatedAt:   issue.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   issue.UpdatedAt.Format(time.RFC3339),
			WebURL:      issue.WebURL,
			Labels:      issue.Labels,
			Project:     issue.Project,
		}
		result[i] = g.ToGenericIssue(gitlabIssue)
	}
	return result, nil
}

// GetPullRequests implements the Integration interface
func (g *GitLabIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	mrs, err := g.GetMergeRequestsNeedingReview(ctx)
	if err != nil {
		return nil, err
	}

	// Convert to generic pull requests
	result := make([]integrations.GenericPullRequest, len(mrs))
	for i, mr := range mrs {
		result[i] = g.ToGenericPullRequest(mr)
	}
	return result, nil
}

// GetWorkItems implements the Integration interface
func (g *GitLabIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	// GitLab doesn't have a direct work items concept like Jira
	// This could be implemented using GitLab issues or epics
	return []integrations.GenericWorkItem{}, nil
}

// GetNotifications implements the Integration interface
func (g *GitLabIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	alerts, err := g.GetSecurityAlerts(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]integrations.GenericNotification, len(alerts))
	for i, alert := range alerts {
		// Convert SecurityAlert to GitLabNotification for the mapper
		gitlabNotif := GitLabNotification{
			ID:        alert.ID,
			Title:     "Security Alert", // SecurityAlert doesn't have Title
			Message:   alert.Description,
			CreatedAt: alert.CreatedAt.Format(time.RFC3339),
			URL:       alert.URL,
		}
		result[i] = g.ToGenericNotification(gitlabNotif)
	}
	return result, nil
}

// GetMessages implements the Integration interface
func (g *GitLabIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	// GitLab doesn't have messaging like Slack
	return []integrations.GenericMessage{}, nil
}

// GetChannels implements the Integration interface
func (g *GitLabIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	// GitLab doesn't have channels like Slack
	return []integrations.GenericChannel{}, nil
}

// SetDryRun implements the Integration interface
func (g *GitLabIntegration) SetDryRun(dryRun bool) {
	g.dryRun = dryRun
}

// GetSchema implements the Integration interface
func (g *GitLabIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "gitlab",
		Name:        "GitLab",
		Description: "Connect to GitLab repositories to track merge requests, issues, and project management",
		Fields: []integrations.IntegrationField{
			{
				Name:        "username",
				Label:       "Username",
				Type:        "text",
				Required:    true,
				Description: "Your GitLab username",
				Placeholder: "your-username",
			},
			{
				Name:        "groups",
				Label:       "Groups",
				Type:        "multiselect",
				Required:    false,
				Description: "GitLab groups to monitor",
				Placeholder: "Select groups...",
			},
			{
				Name:        "projects",
				Label:       "Projects",
				Type:        "multiselect",
				Required:    false,
				Description: "Specific projects to monitor",
				Placeholder: "Select projects...",
			},
		},
		Credentials: []integrations.IntegrationCredential{
			{
				Name:        "token",
				Label:       "Access Token",
				Type:        "token",
				Required:    true,
				Description: "GitLab personal access token",
				Placeholder: "glpat-...",
			},
		},
	}
}

// GetDefaultSettings returns default settings for GitLab integration
func (g *GitLabIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "2h", // GitLab changes less frequently than GitHub
		Enabled:        true,
		CustomSettings: make(map[string]interface{}),
	}
}

// GetSettingsSchema returns the schema for GitLab-specific settings
func (g *GitLabIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
	return integrations.IntegrationSettingsSchema{
		DefaultFetchInterval: "2h",
		FetchIntervalOptions: []integrations.FetchIntervalOption{
			{Value: "30m", Label: "Every 30 minutes"},
			{Value: "1h", Label: "Every hour"},
			{Value: "2h", Label: "Every 2 hours"},
			{Value: "4h", Label: "Every 4 hours"},
			{Value: "8h", Label: "Every 8 hours"},
			{Value: "12h", Label: "Every 12 hours"},
			{Value: "24h", Label: "Daily"},
		},
		CustomFields: []integrations.IntegrationSettingsField{
			{
				Name:        "includeInternalProjects",
				Label:       "Include Internal Projects",
				Type:        "boolean",
				Required:    false,
				Description: "Include internal projects in data fetching",
				Default:     true,
			},
			{
				Name:        "fetchPipelineData",
				Label:       "Fetch Pipeline Data",
				Type:        "boolean",
				Required:    false,
				Description: "Include CI/CD pipeline information",
				Default:     false,
			},
		},
	}
}

// ValidateSettings validates GitLab-specific settings
func (g *GitLabIntegration) ValidateSettings(settings map[string]interface{}) error {
	if includeInternal, ok := settings["includeInternalProjects"]; ok {
		if _, isBool := includeInternal.(bool); !isBool {
			return errors.New("includeInternalProjects must be a boolean")
		}
	}

	if fetchPipelines, ok := settings["fetchPipelineData"]; ok {
		if _, isBool := fetchPipelines.(bool); !isBool {
			return errors.New("fetchPipelineData must be a boolean")
		}
	}

	return nil
}

// NewGitLabIntegration creates a new GitLab integration instance
func NewGitLabIntegration(name string) *GitLabIntegration {
	return &GitLabIntegration{
		Name: name,
	}
}

func init() {
	// Register this integration with the registry
	integrations.RegisterIntegration("gitlab", &GitLabIntegration{})
}
