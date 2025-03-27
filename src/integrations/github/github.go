package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/yourusername/myproject/core/internal/integrations"
	"github.com/yourusername/myproject/pkg/utils"
)

const (
	// DefaultAPIBaseURL is the base URL for the GitHub API
	DefaultAPIBaseURL = "https://api.github.com"
	
	// IntegrationType is the type identifier for GitHub integrations
	IntegrationType = "github"
)

// Integration implements the GitHub integration
type Integration struct {
	Name        string `json:"name"`
	Token       string `json:"token"`
	APIBaseURL  string `json:"api_base_url"`
	Username    string `json:"username"`
	initialized bool
}

// NewIntegration creates a new GitHub integration
func NewIntegration(name string) *Integration {
	return &Integration{
		Name:       name,
		APIBaseURL: DefaultAPIBaseURL,
	}
}

// GetName returns the name of the integration
func (g *Integration) GetName() string {
	return g.Name
}

// GetType returns the type of the integration
func (g *Integration) GetType() string {
	return IntegrationType
}

// Initialize sets up the integration with the necessary configuration
func (g *Integration) Initialize(config map[string]interface{}) error {
	if token, ok := config["token"].(string); ok && token != "" {
		g.Token = token
	} else {
		return errors.New("token is required for GitHub integration")
	}

	if username, ok := config["username"].(string); ok && username != "" {
		g.Username = username
	} else {
		return errors.New("username is required for GitHub integration")
	}

	if apiBaseURL, ok := config["api_base_url"].(string); ok && apiBaseURL != "" {
		g.APIBaseURL = apiBaseURL
	}

	g.initialized = true
	return nil
}

// Validate checks if the integration is properly configured
func (g *Integration) Validate() error {
	if !g.initialized {
		return errors.New("github integration not initialized")
	}
	
	if g.Token == "" {
		return errors.New("github token is required")
	}
	
	if g.Username == "" {
		return errors.New("github username is required")
	}
	
	return nil
}

// GetPullRequests retrieves pull requests created by the user
// Returns a list of pull requests with their details
//
// Options:
// - state: string ("open", "closed", "all") - default: "open"
// - sort: string ("created", "updated", "popularity", "long-running") - default: "created"
// - direction: string ("asc", "desc") - default: "desc"
// - per_page: int - default: 30, max: 100
// - page: int - default: 1
func (g *Integration) GetPullRequests(ctx context.Context, options map[string]interface{}) ([]integrations.PullRequest, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	// Set default options
	if options == nil {
		options = make(map[string]interface{})
	}

	state := getStringOption(options, "state", "open")
	sort := getStringOption(options, "sort", "created")
	direction := getStringOption(options, "direction", "desc")
	perPage := getIntOption(options, "per_page", 30)
	page := getIntOption(options, "page", 1)

	// Construct URL
	url := fmt.Sprintf("%s/search/issues?q=author:%s+type:pr+state:%s&sort=%s&order=%s&per_page=%d&page=%d",
		g.APIBaseURL, g.Username, state, sort, direction, perPage, page)

	// Make API request
	resp, err := g.makeRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Parse response
	var searchResult struct {
		Items []struct {
			Number      int       `json:"number"`
			Title       string    `json:"title"`
			State       string    `json:"state"`
			HTMLURL     string    `json:"html_url"`
			User        User      `json:"user"`
			Body        string    `json:"body"`
			CreatedAt   time.Time `json:"created_at"`
			UpdatedAt   time.Time `json:"updated_at"`
			Repository  Repository `json:"repository"`
			PullRequest struct {
				URL string `json:"url"`
			} `json:"pull_request"`
		} `json:"items"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&searchResult); err != nil {
		return nil, fmt.Errorf("failed to parse GitHub API response: %w", err)
	}

	// Map to our model
	result := make