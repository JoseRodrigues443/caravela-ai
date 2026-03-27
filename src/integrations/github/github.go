package integrations

import (
	"caravela-ai/src/integrations"
	fakergenerator "caravela-ai/src/integrations/faker"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/machinebox/graphql"
)

// GitHubIntegration implements the Integration interface for GitHub
type GitHubIntegration struct {
	Name          string
	Token         string
	Username      string
	Organizations []string
	Repositories  []string
	client        *graphql.Client
	initialized   bool
	config        map[string]interface{}
	dryRun        bool
}

// GitHubPullRequest represents a GitHub pull request
type GitHubPullRequest struct {
	ID            string    `json:"id"`
	Number        int       `json:"number"`
	Title         string    `json:"title"`
	URL           string    `json:"url"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	Repository    string    `json:"repository"`
	Author        string    `json:"author"`
	ReviewStatus  string    `json:"reviewStatus"`
	Mergeable     string    `json:"mergeable"`
	PipelineState string    `json:"pipelineState"`
	Comments      []Comment `json:"comments"`
	ReviewThreads []Comment `json:"reviewThreads"`
}

// Comment represents a comment on GitHub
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

// Issue represents a GitHub issue
type Issue struct {
	ID         string    `json:"id"`
	Number     int       `json:"number"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	URL        string    `json:"url"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	Repository string    `json:"repository"`
	Labels     []string  `json:"labels"`
}

// SecurityAlert represents a GitHub security alert
type SecurityAlert struct {
	ID          string    `json:"id"`
	CreatedAt   time.Time `json:"createdAt"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Repository  string    `json:"repository"`
}

// GetName returns the name of the GitHub integration
func (g *GitHubIntegration) GetName() string {
	return g.Name
}

// Initialize sets up the GitHub integration with the necessary configuration
func (g *GitHubIntegration) Initialize(config map[string]interface{}) error {
	g.config = config

	if token, ok := config["token"].(string); ok {
		g.Token = token
	} else {
		return errors.New("GitHub token is required")
	}

	if username, ok := config["username"].(string); ok {
		g.Username = username
	} else {
		return errors.New("GitHub username is required")
	}

	if orgs, ok := config["organizations"].([]string); ok {
		g.Organizations = orgs
	}

	if repos, ok := config["repositories"].([]string); ok {
		g.Repositories = repos
	}

	// Create an HTTP client with authorization transport
	httpClient := &http.Client{
		Transport: g.createTransport(),
	}

	// Initialize the GraphQL client use custom HTTP client
	client := graphql.NewClient("https://api.github.com/graphql", graphql.WithHTTPClient(httpClient))
	g.client = client
	g.initialized = true

	return nil
}

// Validate checks if the GitHub integration is properly configured
func (g *GitHubIntegration) Validate() error {
	if !g.initialized {
		return errors.New("integration not initialized")
	}

	if g.Token == "" {
		return errors.New("GitHub token is required")
	}

	if g.Username == "" {
		return errors.New("GitHub username is required")
	}

	return nil
}

// GetType returns the type of the integration
func (g *GitHubIntegration) GetType() string {
	return "github"
}

// GetSchema returns the configuration schema for GitHub integration
func (g *GitHubIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "github",
		Name:        "GitHub",
		Description: "Connect to GitHub repositories to track issues, pull requests, and notifications",
		Category:    integrations.IntegrationCategoryDevelopment,
		Icon:        "github",
		Fields: []integrations.IntegrationField{
			{
				Name:        "username",
				Label:       "GitHub Username",
				Type:        "text",
				Required:    true,
				Description: "Your GitHub username",
				Placeholder: "your-username",
				Validation: &integrations.FieldValidation{
					MinLength:    1,
					ErrorMessage: "Username is required",
				},
			},
			{
				Name:        "organizations",
				Label:       "Organizations",
				Type:        "multiselect",
				Required:    false,
				Description: "GitHub organizations to monitor (optional)",
				Placeholder: "Select organizations",
			},
			{
				Name:        "repositories",
				Label:       "Repositories",
				Type:        "multiselect",
				Required:    false,
				Description: "Specific repositories to monitor (optional)",
				Placeholder: "Select repositories",
			},
		},
		Credentials: []integrations.IntegrationCredential{
			{
				Name:        "token",
				Label:       "Personal Access Token",
				Type:        "token",
				Required:    true,
				Description: "GitHub Personal Access Token with appropriate scopes",
				Placeholder: "ghp_xxxxxxxxxxxxxxxxxxxx",
				Validation: &integrations.FieldValidation{
					MinLength:    20,
					Pattern:      "^ghp_[a-zA-Z0-9]{36}$",
					ErrorMessage: "Invalid GitHub token format",
				},
			},
		},
	}
}

// GetDefaultSettings returns default settings for GitHub integration
func (g *GitHubIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "1h", // GitHub changes frequently, so check every hour
		Enabled:        true,
		CustomSettings: make(map[string]interface{}),
	}
}

// GetSettingsSchema returns the schema for GitHub-specific settings
func (g *GitHubIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
	return integrations.IntegrationSettingsSchema{
		DefaultFetchInterval: "1h",
		FetchIntervalOptions: []integrations.FetchIntervalOption{
			{Value: "15m", Label: "Every 15 minutes"},
			{Value: "30m", Label: "Every 30 minutes"},
			{Value: "1h", Label: "Every hour"},
			{Value: "2h", Label: "Every 2 hours"},
			{Value: "6h", Label: "Every 6 hours"},
			{Value: "12h", Label: "Every 12 hours"},
			{Value: "24h", Label: "Daily"},
		},
		CustomFields: []integrations.IntegrationSettingsField{
			{
				Name:        "includePublicRepos",
				Label:       "Include Public Repositories",
				Type:        "boolean",
				Required:    false,
				Description: "Include public repositories in data fetching",
				Default:     true,
			},
			{
				Name:        "maxIssuesPerRepo",
				Label:       "Max Issues Per Repository",
				Type:        "number",
				Required:    false,
				Description: "Maximum number of issues to fetch per repository",
				Default:     100,
				Validation: &integrations.FieldValidation{
					MinLength: 1,
					MaxLength: 1000,
				},
			},
		},
	}
}

// ValidateSettings validates GitHub-specific settings
func (g *GitHubIntegration) ValidateSettings(settings map[string]interface{}) error {
	if includePublic, ok := settings["includePublicRepos"]; ok {
		if _, isBool := includePublic.(bool); !isBool {
			return errors.New("includePublicRepos must be a boolean")
		}
	}

	if maxIssues, ok := settings["maxIssuesPerRepo"]; ok {
		if num, isFloat := maxIssues.(float64); isFloat {
			if num < 1 || num > 1000 {
				return errors.New("maxIssuesPerRepo must be between 1 and 1000")
			}
		} else {
			return errors.New("maxIssuesPerRepo must be a number")
		}
	}

	return nil
}

// SetDryRun sets the dry run mode for the integration
func (g *GitHubIntegration) SetDryRun(dryRun bool) {
	g.dryRun = dryRun
}

// createTransport creates an HTTP transport with authentication for GitHub API
func (g *GitHubIntegration) createTransport() http.RoundTripper {
	return &authTransport{
		token:     g.Token,
		transport: http.DefaultTransport,
	}
}

// authTransport is a custom HTTP transport for GitHub API authentication
type authTransport struct {
	token     string
	transport http.RoundTripper
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "bearer "+t.token)
	return t.transport.RoundTrip(req)
}

// GetPullRequestsNeedingReview fetches PRs that need the user's review
func (g *GitHubIntegration) GetPullRequestsNeedingReview(ctx context.Context) ([]GitHubPullRequest, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	// Correct approach: Use a formatted search query string
	searchQuery := fmt.Sprintf("is:open is:pr review-requested:%s", g.Username)

	query := `
	query($searchQuery: String!) {
		search(query: $searchQuery, type: ISSUE, first: 100) {
			nodes {
				... on PullRequest {
					id
					number
					title
					url
					createdAt
					updatedAt
					repository {
						nameWithOwner
					}
					author {
						login
					}
					reviewDecision
					mergeable
					commits(last: 1) {
						nodes {
							commit {
								statusCheckRollup {
									state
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
	req.Var("searchQuery", searchQuery) // Pass the complete search query as a variable

	var response struct {
		Search struct {
			Nodes []struct {
				ID         string `json:"id"`
				Number     int    `json:"number"`
				Title      string `json:"title"`
				URL        string `json:"url"`
				CreatedAt  string `json:"createdAt"`
				UpdatedAt  string `json:"updatedAt"`
				Repository struct {
					NameWithOwner string `json:"nameWithOwner"`
				} `json:"repository"`
				Author struct {
					Login string `json:"login"`
				} `json:"author"`
				ReviewDecision string `json:"reviewDecision"`
				Mergeable      string `json:"mergeable"`
				Commits        struct {
					Nodes []struct {
						Commit struct {
							StatusCheckRollup struct {
								State string `json:"state"`
							} `json:"statusCheckRollup"`
						} `json:"commit"`
					} `json:"nodes"`
				} `json:"commits"`
			} `json:"nodes"`
		} `json:"search"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	prs := make([]GitHubPullRequest, 0, len(response.Search.Nodes))
	for _, node := range response.Search.Nodes {
		createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, node.UpdatedAt)

		pipelineState := "UNKNOWN"
		if len(node.Commits.Nodes) > 0 && node.Commits.Nodes[0].Commit.StatusCheckRollup.State != "" {
			pipelineState = node.Commits.Nodes[0].Commit.StatusCheckRollup.State
		}

		prs = append(prs, GitHubPullRequest{
			ID:            node.ID,
			Number:        node.Number,
			Title:         node.Title,
			URL:           node.URL,
			CreatedAt:     createdAt,
			UpdatedAt:     updatedAt,
			Repository:    node.Repository.NameWithOwner,
			Author:        node.Author.Login,
			ReviewStatus:  node.ReviewDecision,
			Mergeable:     node.Mergeable,
			PipelineState: pipelineState,
		})
	}

	return prs, nil
}

// GetUserPullRequests fetches PRs created by the user
func (g *GitHubIntegration) GetUserPullRequests(ctx context.Context) ([]GitHubPullRequest, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	// Correct approach: Use a formatted search query string
	searchQuery := fmt.Sprintf("is:open is:pr author:%s", g.Username)

	query := `
	query($searchQuery: String!) {
		search(query: $searchQuery, type: ISSUE, first: 100) {
			nodes {
				... on PullRequest {
					id
					number
					title
					url
					createdAt
					updatedAt
					repository {
						nameWithOwner
					}
					author {
						login
					}
					reviewDecision
					mergeable
					commits(last: 1) {
						nodes {
							commit {
								statusCheckRollup {
									state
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
	req.Var("searchQuery", searchQuery) // Pass the complete search query as a variable

	var response struct {
		Search struct {
			Nodes []struct {
				ID         string `json:"id"`
				Number     int    `json:"number"`
				Title      string `json:"title"`
				URL        string `json:"url"`
				CreatedAt  string `json:"createdAt"`
				UpdatedAt  string `json:"updatedAt"`
				Repository struct {
					NameWithOwner string `json:"nameWithOwner"`
				} `json:"repository"`
				Author struct {
					Login string `json:"login"`
				} `json:"author"`
				ReviewDecision string `json:"reviewDecision"`
				Mergeable      string `json:"mergeable"`
				Commits        struct {
					Nodes []struct {
						Commit struct {
							StatusCheckRollup struct {
								State string `json:"state"`
							} `json:"statusCheckRollup"`
						} `json:"commit"`
					} `json:"nodes"`
				} `json:"commits"`
			} `json:"nodes"`
		} `json:"search"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	prs := make([]GitHubPullRequest, 0, len(response.Search.Nodes))
	for _, node := range response.Search.Nodes {
		createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, node.UpdatedAt)

		pipelineState := "UNKNOWN"
		if len(node.Commits.Nodes) > 0 && node.Commits.Nodes[0].Commit.StatusCheckRollup.State != "" {
			pipelineState = node.Commits.Nodes[0].Commit.StatusCheckRollup.State
		}

		prs = append(prs, GitHubPullRequest{
			ID:            node.ID,
			Number:        node.Number,
			Title:         node.Title,
			URL:           node.URL,
			CreatedAt:     createdAt,
			UpdatedAt:     updatedAt,
			Repository:    node.Repository.NameWithOwner,
			Author:        node.Author.Login,
			ReviewStatus:  node.ReviewDecision,
			Mergeable:     node.Mergeable,
			PipelineState: pipelineState,
		})
	}

	return prs, nil
}

// GetPullRequestComments fetches comments on PRs relevant to the user
func (g *GitHubIntegration) GetPullRequestComments(ctx context.Context, prNumber int, repo string) ([]Comment, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	// Parse the owner and repo name
	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid repository format: %s", repo)
	}
	owner, repoName := parts[0], parts[1]

	query := `
	query($owner: String!, $name: String!, $number: Int!) {
		repository(owner: $owner, name: $name) {
			pullRequest(number: $number) {
				comments(first: 100) {
					nodes {
						id
						body
						createdAt
						author {
							login
						}
						url
					}
				}
				reviewThreads(first: 100) {
					nodes {
						comments(first: 100) {
							nodes {
								id
								body
								createdAt
								author {
									login
								}
								url
								path
								line
							}
						}
					}
				}
			}
		}
	}
	`

	req := graphql.NewRequest(query)
	req.Var("owner", owner)
	req.Var("name", repoName)
	req.Var("number", prNumber)

	var response struct {
		Repository struct {
			PullRequest struct {
				Comments struct {
					Nodes []struct {
						ID        string `json:"id"`
						Body      string `json:"body"`
						CreatedAt string `json:"createdAt"`
						Author    struct {
							Login string `json:"login"`
						} `json:"author"`
						URL string `json:"url"`
					} `json:"nodes"`
				} `json:"comments"`
				ReviewThreads struct {
					Nodes []struct {
						Comments struct {
							Nodes []struct {
								ID        string `json:"id"`
								Body      string `json:"body"`
								CreatedAt string `json:"createdAt"`
								Author    struct {
									Login string `json:"login"`
								} `json:"author"`
								URL  string `json:"url"`
								Path string `json:"path"`
								Line int    `json:"line"`
							} `json:"nodes"`
						} `json:"comments"`
					} `json:"nodes"`
				} `json:"reviewThreads"`
			} `json:"pullRequest"`
		} `json:"repository"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	var comments []Comment

	// Process regular comments
	for _, node := range response.Repository.PullRequest.Comments.Nodes {
		createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)

		// Check if the comment mentions the user or is from the user
		if strings.Contains(node.Body, "@"+g.Username) || node.Author.Login == g.Username {
			comments = append(comments, Comment{
				ID:        node.ID,
				Body:      node.Body,
				CreatedAt: createdAt,
				Author:    node.Author.Login,
				URL:       node.URL,
			})
		}
	}

	// Process review thread comments
	for _, thread := range response.Repository.PullRequest.ReviewThreads.Nodes {
		for _, node := range thread.Comments.Nodes {
			createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)

			// Check if the comment mentions the user or is from the user
			if strings.Contains(node.Body, "@"+g.Username) || node.Author.Login == g.Username {
				comments = append(comments, Comment{
					ID:        node.ID,
					Body:      node.Body,
					CreatedAt: createdAt,
					Author:    node.Author.Login,
					URL:       node.URL,
					Path:      node.Path,
					Line:      node.Line,
				})
			}
		}
	}

	return comments, nil
}

// GetPullRequestDiff fetches the diff for a PR (returns file-level info)
func (g *GitHubIntegration) GetPullRequestDiff(ctx context.Context, prNumber int, repo string) ([]Diff, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	// Parse the owner and repo name
	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid repository format: %s", repo)
	}
	owner, repoName := parts[0], parts[1]

	// The GitHub GraphQL API doesn't provide direct access to the raw patch anymore
	// We'll use the files data that is available
	query := `
	query($owner: String!, $name: String!, $number: Int!) {
		repository(owner: $owner, name: $name) {
			pullRequest(number: $number) {
				files(first: 100) {
					nodes {
						path
						additions
						deletions
						changeType
					}
				}
			}
		}
	}
	`

	req := graphql.NewRequest(query)
	req.Var("owner", owner)
	req.Var("name", repoName)
	req.Var("number", prNumber)

	var response struct {
		Repository struct {
			PullRequest struct {
				Files struct {
					Nodes []struct {
						Path       string `json:"path"`
						Additions  int    `json:"additions"`
						Deletions  int    `json:"deletions"`
						ChangeType string `json:"changeType"`
					} `json:"nodes"`
				} `json:"files"`
			} `json:"pullRequest"`
		} `json:"repository"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	diffs := make([]Diff, 0, len(response.Repository.PullRequest.Files.Nodes))
	for _, node := range response.Repository.PullRequest.Files.Nodes {
		diffs = append(diffs, Diff{
			FilePath:    node.Path,
			Additions:   node.Additions,
			Deletions:   node.Deletions,
			ChangedFile: node.ChangeType,
			// Patch is not available via GraphQL anymore, would need REST API for that
			Patch: "",
		})
	}

	return diffs, nil
}

// GetPullRequestDiffPatch fetches the full diff patch for a PR using REST API
func (g *GitHubIntegration) GetPullRequestDiffPatch(ctx context.Context, prNumber int, repo string) (string, error) {
	if err := g.Validate(); err != nil {
		return "", err
	}

	// Parse the owner and repo name
	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid repository format: %s", repo)
	}
	owner, repoName := parts[0], parts[1]

	// GitHub REST API endpoint for PR diff
	// Format: GET /repos/:owner/:repo/pulls/:number with Accept header or GET /repos/:owner/:repo/pulls/:number.diff
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls/%d.diff", owner, repoName, prNumber)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+g.Token)
	req.Header.Set("Accept", "application/vnd.github.v3.diff")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	// Read the diff directly from the response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	return string(bodyBytes), nil
}

// GetPipelineStatus fetches the status of CI/CD pipelines for a PR
func (g *GitHubIntegration) GetPipelineStatus(ctx context.Context, prNumber int, repo string) (string, error) {
	if err := g.Validate(); err != nil {
		return "", err
	}

	// Parse the owner and repo name
	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid repository format: %s", repo)
	}
	owner, repoName := parts[0], parts[1]

	query := `
	query($owner: String!, $name: String!, $number: Int!) {
		repository(owner: $owner, name: $name) {
			pullRequest(number: $number) {
				commits(last: 1) {
					nodes {
						commit {
							statusCheckRollup {
								state
								contexts(first: 10) {
									nodes {
										... on StatusContext {
											state
											context
											description
										}
										... on CheckRun {
											status
											conclusion
											name
											title
										}
									}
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
	req.Var("owner", owner)
	req.Var("name", repoName)
	req.Var("number", prNumber)

	var response struct {
		Repository struct {
			PullRequest struct {
				Commits struct {
					Nodes []struct {
						Commit struct {
							StatusCheckRollup struct {
								State    string `json:"state"`
								Contexts struct {
									Nodes []struct {
										State       string `json:"state"`
										Context     string `json:"context"`
										Description string `json:"description"`
										Status      string `json:"status"`
										Conclusion  string `json:"conclusion"`
										Name        string `json:"name"`
										Title       string `json:"title"`
									} `json:"nodes"`
								} `json:"contexts"`
							} `json:"statusCheckRollup"`
						} `json:"commit"`
					} `json:"nodes"`
				} `json:"commits"`
			} `json:"pullRequest"`
		} `json:"repository"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return "", fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	if len(response.Repository.PullRequest.Commits.Nodes) == 0 {
		return "UNKNOWN", nil
	}

	commit := response.Repository.PullRequest.Commits.Nodes[0].Commit
	if commit.StatusCheckRollup.State == "" {
		return "NO_STATUS", nil
	}

	return commit.StatusCheckRollup.State, nil
}

// GetAssignedIssues fetches open issues assigned to the user
func (g *GitHubIntegration) GetAssignedIssues(ctx context.Context) ([]Issue, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	// Correct approach: Use a formatted search query string
	searchQuery := fmt.Sprintf("is:open is:issue assignee:%s", g.Username)

	query := `
	query($searchQuery: String!) {
		search(query: $searchQuery, type: ISSUE, first: 100) {
			nodes {
				... on Issue {
					id
					number
					title
					body
					url
					createdAt
					updatedAt
					repository {
						nameWithOwner
					}
					labels(first: 10) {
						nodes {
							name
						}
					}
				}
			}
		}
	}
	`

	req := graphql.NewRequest(query)
	req.Var("searchQuery", searchQuery) // Pass the complete search query as a variable

	var response struct {
		Search struct {
			Nodes []struct {
				ID         string `json:"id"`
				Number     int    `json:"number"`
				Title      string `json:"title"`
				Body       string `json:"body"`
				URL        string `json:"url"`
				CreatedAt  string `json:"createdAt"`
				UpdatedAt  string `json:"updatedAt"`
				Repository struct {
					NameWithOwner string `json:"nameWithOwner"`
				} `json:"repository"`
				Labels struct {
					Nodes []struct {
						Name string `json:"name"`
					} `json:"nodes"`
				} `json:"labels"`
			} `json:"nodes"`
		} `json:"search"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	issues := make([]Issue, 0, len(response.Search.Nodes))
	for _, node := range response.Search.Nodes {
		createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)
		updatedAt, _ := time.Parse(time.RFC3339, node.UpdatedAt)

		labels := make([]string, 0, len(node.Labels.Nodes))
		for _, label := range node.Labels.Nodes {
			labels = append(labels, label.Name)
		}

		issues = append(issues, Issue{
			ID:         node.ID,
			Number:     node.Number,
			Title:      node.Title,
			Body:       node.Body,
			URL:        node.URL,
			CreatedAt:  createdAt,
			UpdatedAt:  updatedAt,
			Repository: node.Repository.NameWithOwner,
			Labels:     labels,
		})
	}

	return issues, nil
}

// GetMentions fetches comments that mention the user
func (g *GitHubIntegration) GetMentions(ctx context.Context) ([]Comment, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	// Correct approach: Use a formatted search query string
	searchQuery := fmt.Sprintf("is:open mentions:%s", g.Username)

	query := `
	query($searchQuery: String!) {
		search(query: $searchQuery, type: ISSUE, first: 100) {
			nodes {
				... on Issue {
					id
					title
					url
					comments(first: 20) {
						nodes {
							id
							body
							createdAt
							author {
								login
							}
							url
						}
					}
				}
				... on PullRequest {
					id
					title
					url
					comments(first: 20) {
						nodes {
							id
							body
							createdAt
							author {
								login
							}
							url
						}
					}
				}
			}
		}
	}
	`

	req := graphql.NewRequest(query)
	req.Var("searchQuery", searchQuery) // Pass the complete search query as a variable

	var response struct {
		Search struct {
			Nodes []struct {
				ID       string `json:"id"`
				Title    string `json:"title"`
				URL      string `json:"url"`
				Comments struct {
					Nodes []struct {
						ID        string `json:"id"`
						Body      string `json:"body"`
						CreatedAt string `json:"createdAt"`
						Author    struct {
							Login string `json:"login"`
						} `json:"author"`
						URL string `json:"url"`
					} `json:"nodes"`
				} `json:"comments"`
			} `json:"nodes"`
		} `json:"search"`
	}

	if err := g.client.Run(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("failed to execute GraphQL query: %w", err)
	}

	var comments []Comment
	for _, node := range response.Search.Nodes {
		for _, comment := range node.Comments.Nodes {
			if strings.Contains(comment.Body, "@"+g.Username) {
				createdAt, _ := time.Parse(time.RFC3339, comment.CreatedAt)

				comments = append(comments, Comment{
					ID:        comment.ID,
					Body:      comment.Body,
					CreatedAt: createdAt,
					Author:    comment.Author.Login,
					URL:       comment.URL,
				})
			}
		}
	}

	return comments, nil
}

// GetSecurityAlerts fetches security alerts for repositories
func (g *GitHubIntegration) GetSecurityAlerts(ctx context.Context) ([]SecurityAlert, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	if len(g.Repositories) == 0 {
		return nil, errors.New("no repositories configured")
	}

	alerts := []SecurityAlert{}

	for _, repoFullName := range g.Repositories {
		parts := strings.Split(repoFullName, "/")
		if len(parts) != 2 {
			continue
		}
		owner, repoName := parts[0], parts[1]

		query := `
		query($owner: String!, $name: String!) {
			repository(owner: $owner, name: $name) {
				vulnerabilityAlerts(first: 100) {
					nodes {
						id
						createdAt
						securityVulnerability {
							severity
							advisory {
								description
							}
						}
					}
				}
			}
		}
		`

		req := graphql.NewRequest(query)
		req.Var("owner", owner)
		req.Var("name", repoName)

		var response struct {
			Repository struct {
				VulnerabilityAlerts struct {
					Nodes []struct {
						ID                    string `json:"id"`
						CreatedAt             string `json:"createdAt"`
						SecurityVulnerability struct {
							Severity string `json:"severity"`
							Advisory struct {
								Description string `json:"description"`
							} `json:"advisory"`
						} `json:"securityVulnerability"`
					} `json:"nodes"`
				} `json:"vulnerabilityAlerts"`
			} `json:"repository"`
		}

		if err := g.client.Run(ctx, req, &response); err != nil {
			continue
		}

		for _, node := range response.Repository.VulnerabilityAlerts.Nodes {
			createdAt, _ := time.Parse(time.RFC3339, node.CreatedAt)

			alerts = append(alerts, SecurityAlert{
				ID:          node.ID,
				CreatedAt:   createdAt,
				Severity:    node.SecurityVulnerability.Severity,
				Description: node.SecurityVulnerability.Advisory.Description,
				URL:         fmt.Sprintf("https://github.com/%s/security/dependabot", repoFullName),
				Repository:  repoFullName,
			})
		}
	}

	return alerts, nil
}

// NewGitHubIntegration creates a new GitHub integration instance
func NewGitHubIntegration(name string) *GitHubIntegration {
	return &GitHubIntegration{
		Name: name,
	}
}

// GetUsers implements the Integration interface
func (g *GitHubIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	if g.dryRun {
		// Import faker package for dry run mode
		return getFakeUsers(3), nil
	}
	// This would need to be implemented based on GitHub's API
	// For now, return empty slice
	return []integrations.GenericUser{}, nil
}

// GetIssues implements the Integration interface
func (g *GitHubIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	if g.dryRun {
		return getFakeIssues(5, "github"), nil
	}

	issues, err := g.GetAssignedIssues(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]integrations.GenericIssue, len(issues))
	for i, issue := range issues {
		result[i] = g.ToGenericIssue(issue)
	}
	return result, nil
}

// GetPullRequests implements the Integration interface
func (g *GitHubIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	if g.dryRun {
		return getFakePullRequests(5, "github"), nil
	}

	prs, err := g.GetPullRequestsNeedingReview(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]integrations.GenericPullRequest, len(prs))
	for i, pr := range prs {
		genericPR := g.ToGenericPullRequest(pr)

		// Fetch and include the diff for the PR
		if pr.Number > 0 && pr.Repository != "" {
			diff, err := g.GetPullRequestDiffPatch(ctx, pr.Number, pr.Repository)
			if err == nil {
				genericPR.Diff = diff
			}
			// Continue even if diff fetch fails - we still want to return the PR
		}

		result[i] = genericPR
	}
	return result, nil
}

// GetWorkItems implements the Integration interface
func (g *GitHubIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	if g.dryRun {
		return getFakeWorkItems(3, "github"), nil
	}
	// GitHub doesn't have a direct work item concept
	return []integrations.GenericWorkItem{}, nil
}

// GetNotifications implements the Integration interface
func (g *GitHubIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	if g.dryRun {
		return getFakeNotifications(4, "github"), nil
	}

	alerts, err := g.GetSecurityAlerts(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]integrations.GenericNotification, len(alerts))
	for i, alert := range alerts {
		result[i] = g.ToGenericNotification(alert)
	}
	return result, nil
}

// GetMessages implements the Integration interface
func (g *GitHubIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	if g.dryRun {
		return getFakeMessages(3, "github"), nil
	}
	// GitHub doesn't have a direct message concept
	return []integrations.GenericMessage{}, nil
}

// GetChannels implements the Integration interface
func (g *GitHubIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	if g.dryRun {
		return getFakeChannels(2, "github"), nil
	}
	// GitHub doesn't have a direct channel concept
	return []integrations.GenericChannel{}, nil
}

// Fake data helper functions that use the faker package
func getFakeUsers(count int) []integrations.GenericUser {
	// Use a separate package to avoid import cycles
	return fakergenerator.GenerateFakeUsers(count)
}

func getFakeIssues(count int, source string) []integrations.GenericIssue {
	return fakergenerator.GenerateFakeIssues(count, source)
}

func getFakePullRequests(count int, source string) []integrations.GenericPullRequest {
	return fakergenerator.GenerateFakePullRequests(count, source)
}

func getFakeWorkItems(count int, source string) []integrations.GenericWorkItem {
	return fakergenerator.GenerateFakeWorkItems(count, source)
}

func getFakeNotifications(count int, source string) []integrations.GenericNotification {
	return fakergenerator.GenerateFakeNotifications(count, source)
}

func getFakeMessages(count int, source string) []integrations.GenericMessage {
	return fakergenerator.GenerateFakeMessages(count, source)
}

func getFakeChannels(count int, source string) []integrations.GenericChannel {
	return fakergenerator.GenerateFakeChannels(count, source)
}

// GetActions returns the list of actions supported by GitHub integration
func (g *GitHubIntegration) GetActions() []integrations.IntegrationAction {
	return []integrations.IntegrationAction{
		{
			ID:          "create_issue",
			Name:        "Create Issue",
			Description: "Create a new GitHub issue in a repository",
			Category:    "create",
			EntityTypes: []string{"GenericNotification", "GenericMessage"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "repository",
					Label:       "Repository",
					Type:        "text",
					Required:    true,
					Description: "Repository in format 'owner/repo'",
					Placeholder: "owner/repository-name",
				},
				{
					Name:        "title",
					Label:       "Title",
					Type:        "text",
					Required:    true,
					Description: "Issue title",
				},
				{
					Name:        "body",
					Label:       "Body",
					Type:        "textarea",
					Required:    false,
					Description: "Issue description/body",
				},
				{
					Name:        "labels",
					Label:       "Labels",
					Type:        "multiselect",
					Required:    false,
					Description: "Labels to attach to the issue",
				},
			},
		},
		{
			ID:          "comment_on_issue",
			Name:        "Comment on Issue",
			Description: "Add a comment to an existing GitHub issue",
			Category:    "update",
			EntityTypes: []string{"GenericIssue", "GenericNotification"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "repository",
					Label:       "Repository",
					Type:        "text",
					Required:    true,
					Description: "Repository in format 'owner/repo'",
					Placeholder: "owner/repository-name",
				},
				{
					Name:        "issue_number",
					Label:       "Issue Number",
					Type:        "number",
					Required:    true,
					Description: "Issue number",
				},
				{
					Name:        "body",
					Label:       "Comment Body",
					Type:        "textarea",
					Required:    true,
					Description: "Comment content",
				},
			},
		},
		{
			ID:          "comment_on_pr",
			Name:        "Comment on Pull Request",
			Description: "Add a comment to an existing pull request",
			Category:    "update",
			EntityTypes: []string{"GenericPullRequest", "GenericNotification"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "repository",
					Label:       "Repository",
					Type:        "text",
					Required:    true,
					Description: "Repository in format 'owner/repo'",
					Placeholder: "owner/repository-name",
				},
				{
					Name:        "pr_number",
					Label:       "Pull Request Number",
					Type:        "number",
					Required:    true,
					Description: "Pull request number",
				},
				{
					Name:        "body",
					Label:       "Comment Body",
					Type:        "textarea",
					Required:    true,
					Description: "Comment content",
				},
			},
		},
		{
			ID:          "update_issue_labels",
			Name:        "Update Issue Labels",
			Description: "Update labels on a GitHub issue",
			Category:    "update",
			EntityTypes: []string{"GenericIssue"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "repository",
					Label:       "Repository",
					Type:        "text",
					Required:    true,
					Description: "Repository in format 'owner/repo'",
					Placeholder: "owner/repository-name",
				},
				{
					Name:        "issue_number",
					Label:       "Issue Number",
					Type:        "number",
					Required:    true,
					Description: "Issue number",
				},
				{
					Name:        "labels",
					Label:       "Labels",
					Type:        "multiselect",
					Required:    true,
					Description: "Labels to set on the issue",
				},
			},
		},
	}
}

// ExecuteAction executes an action for GitHub integration
func (g *GitHubIntegration) ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*integrations.ActionResult, error) {
	if err := g.Validate(); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Integration not validated: %v", err),
		}, nil
	}

	if g.dryRun {
		return &integrations.ActionResult{
			Success: true,
			Message: fmt.Sprintf("[DRY RUN] Would execute action '%s'", actionID),
			Data:    map[string]interface{}{"action": actionID, "params": params},
		}, nil
	}

	switch actionID {
	case "create_issue":
		return g.createIssue(ctx, params)
	case "comment_on_issue":
		return g.commentOnIssue(ctx, params)
	case "comment_on_pr":
		return g.commentOnPR(ctx, params)
	case "update_issue_labels":
		return g.updateIssueLabels(ctx, params)
	default:
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown action: %s", actionID),
		}, nil
	}
}

// createIssue creates a new GitHub issue
func (g *GitHubIntegration) createIssue(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	repo, _ := params["repository"].(string)
	title, _ := params["title"].(string)
	body, _ := params["body"].(string)

	if repo == "" || title == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "repository and title are required",
		}, nil
	}

	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return &integrations.ActionResult{
			Success: false,
			Error:   "repository must be in format 'owner/repo'",
		}, nil
	}

	type IssueRequest struct {
		Title  string   `json:"title"`
		Body   string   `json:"body,omitempty"`
		Labels []string `json:"labels,omitempty"`
	}

	reqBody := IssueRequest{Title: title, Body: body}
	if labels, ok := params["labels"].([]string); ok {
		reqBody.Labels = labels
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues", parts[0], parts[1])
	jsonBody, _ := json.Marshal(reqBody)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(jsonBody)))
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create request: %v", err),
		}, nil
	}

	httpReq.Header.Set("Authorization", "Bearer "+g.Token)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to execute request: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("GitHub API returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}, nil
	}

	var issueResponse struct {
		ID     int    `json:"id"`
		Number int    `json:"number"`
		URL    string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&issueResponse); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to decode response: %v", err),
		}, nil
	}

	return &integrations.ActionResult{
		Success:   true,
		Message:   fmt.Sprintf("Issue #%d created successfully", issueResponse.Number),
		EntityID:  fmt.Sprintf("%d", issueResponse.ID),
		EntityURL: issueResponse.URL,
		Data: map[string]interface{}{
			"number": issueResponse.Number,
			"id":     issueResponse.ID,
		},
	}, nil
}

// commentOnIssue adds a comment to a GitHub issue
func (g *GitHubIntegration) commentOnIssue(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	repo, _ := params["repository"].(string)
	issueNum, ok := params["issue_number"].(float64)
	if !ok {
		return &integrations.ActionResult{
			Success: false,
			Error:   "issue_number must be a number",
		}, nil
	}
	body, _ := params["body"].(string)

	if repo == "" || body == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "repository and body are required",
		}, nil
	}

	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return &integrations.ActionResult{
			Success: false,
			Error:   "repository must be in format 'owner/repo'",
		}, nil
	}

	type CommentRequest struct {
		Body string `json:"body"`
	}

	reqBody := CommentRequest{Body: body}
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues/%.0f/comments", parts[0], parts[1], issueNum)
	jsonBody, _ := json.Marshal(reqBody)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(jsonBody)))
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create request: %v", err),
		}, nil
	}

	httpReq.Header.Set("Authorization", "Bearer "+g.Token)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to execute request: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("GitHub API returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}, nil
	}

	var commentResponse struct {
		ID  int    `json:"id"`
		URL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&commentResponse); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to decode response: %v", err),
		}, nil
	}

	return &integrations.ActionResult{
		Success:   true,
		Message:   "Comment added successfully",
		EntityID:  fmt.Sprintf("%d", commentResponse.ID),
		EntityURL: commentResponse.URL,
	}, nil
}

// commentOnPR adds a comment to a GitHub pull request
func (g *GitHubIntegration) commentOnPR(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	repo, _ := params["repository"].(string)
	prNum, ok := params["pr_number"].(float64)
	if !ok {
		return &integrations.ActionResult{
			Success: false,
			Error:   "pr_number must be a number",
		}, nil
	}
	body, _ := params["body"].(string)

	if repo == "" || body == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "repository and body are required",
		}, nil
	}

	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return &integrations.ActionResult{
			Success: false,
			Error:   "repository must be in format 'owner/repo'",
		}, nil
	}

	type CommentRequest struct {
		Body string `json:"body"`
	}

	reqBody := CommentRequest{Body: body}
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls/%.0f/comments", parts[0], parts[1], prNum)
	jsonBody, _ := json.Marshal(reqBody)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(jsonBody)))
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create request: %v", err),
		}, nil
	}

	httpReq.Header.Set("Authorization", "Bearer "+g.Token)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to execute request: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("GitHub API returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}, nil
	}

	var commentResponse struct {
		ID  int    `json:"id"`
		URL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&commentResponse); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to decode response: %v", err),
		}, nil
	}

	return &integrations.ActionResult{
		Success:   true,
		Message:   "Comment added to PR successfully",
		EntityID:  fmt.Sprintf("%d", commentResponse.ID),
		EntityURL: commentResponse.URL,
	}, nil
}

// updateIssueLabels updates labels on a GitHub issue
func (g *GitHubIntegration) updateIssueLabels(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	repo, _ := params["repository"].(string)
	issueNum, ok := params["issue_number"].(float64)
	if !ok {
		return &integrations.ActionResult{
			Success: false,
			Error:   "issue_number must be a number",
		}, nil
	}
	labels, _ := params["labels"].([]string)

	if repo == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "repository is required",
		}, nil
	}

	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return &integrations.ActionResult{
			Success: false,
			Error:   "repository must be in format 'owner/repo'",
		}, nil
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues/%.0f/labels", parts[0], parts[1], issueNum)
	jsonBody, _ := json.Marshal(labels)
	httpReq, err := http.NewRequestWithContext(ctx, "PUT", url, strings.NewReader(string(jsonBody)))
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create request: %v", err),
		}, nil
	}

	httpReq.Header.Set("Authorization", "Bearer "+g.Token)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to execute request: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("GitHub API returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}, nil
	}

	return &integrations.ActionResult{
		Success: true,
		Message: "Issue labels updated successfully",
	}, nil
}

func init() {
	// Register this integration with the registry
	integrations.RegisterIntegration("github", &GitHubIntegration{})
}
