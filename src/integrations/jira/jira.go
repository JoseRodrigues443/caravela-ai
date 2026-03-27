package integrations

import (
	"caravela-ai/src/integrations"
	fakergenerator "caravela-ai/src/integrations/faker"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	jira "github.com/andygrunwald/go-jira"
)

// JiraIntegration implements the Integration interface for Jira
type JiraIntegration struct {
	Name        string
	BaseURL     string
	Username    string
	APIToken    string
	ProjectKeys []string
	client      *jira.Client
	initialized bool
	dryRun      bool
}

// JiraIssue represents a Jira issue
type JiraIssue struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	Summary     string    `json:"summary"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	Assignee    string    `json:"assignee"`
	Reporter    string    `json:"reporter"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Project     string    `json:"project"`
	IssueType   string    `json:"issueType"`
	Labels      []string  `json:"labels"`
	Comments    []Comment `json:"comments"`
}

// Comment represents a comment on Jira
type Comment struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
	Author    string    `json:"author"`
	URL       string    `json:"url"`
}

// StatusChange represents a change in issue status
type StatusChange struct {
	IssueID   string    `json:"issueID"`
	IssueKey  string    `json:"issueKey"`
	Summary   string    `json:"summary"`
	OldStatus string    `json:"oldStatus"`
	NewStatus string    `json:"newStatus"`
	ChangedBy string    `json:"changedBy"`
	ChangedAt time.Time `json:"changedAt"`
	URL       string    `json:"url"`
}

// WorklogEntry represents a time tracking entry
type WorklogEntry struct {
	ID               string    `json:"id"`
	IssueID          string    `json:"issueID"`
	IssueKey         string    `json:"issueKey"`
	Author           string    `json:"author"`
	TimeSpent        string    `json:"timeSpent"`
	TimeSpentSeconds int       `json:"timeSpentSeconds"`
	Comment          string    `json:"comment"`
	CreatedAt        time.Time `json:"createdAt"`
	URL              string    `json:"url"`
}

// Sprint represents a sprint in Jira
type Sprint struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	State        string    `json:"state"`
	StartDate    time.Time `json:"startDate"`
	EndDate      time.Time `json:"endDate"`
	CompleteDate time.Time `json:"completeDate"`
	BoardID      int       `json:"boardID"`
}

// Notification represents a Jira notification
type Notification struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
	IsRead    bool      `json:"isRead"`
	URL       string    `json:"url"`
}

// GetName returns the name of the Jira integration
func (j *JiraIntegration) GetName() string {
	return j.Name
}

// Initialize sets up the Jira integration with the necessary configuration
func (j *JiraIntegration) Initialize(config map[string]interface{}) error {
	if baseURL, ok := config["baseURL"].(string); ok {
		j.BaseURL = baseURL
	} else {
		return errors.New("jira base URL is required")
	}

	if username, ok := config["username"].(string); ok {
		j.Username = username
	} else {
		return errors.New("jira username is required")
	}

	if apiToken, ok := config["apiToken"].(string); ok {
		j.APIToken = apiToken
	} else {
		return errors.New("jira API token is required")
	}

	if projects, ok := config["projectKeys"].([]string); ok {
		j.ProjectKeys = projects
	}

	// Create a basic auth transport for Jira client
	tp := jira.BasicAuthTransport{
		Username: j.Username,
		Password: j.APIToken,
	}

	client, err := jira.NewClient(tp.Client(), j.BaseURL)
	if err != nil {
		return fmt.Errorf("failed to create Jira client: %w", err)
	}

	j.client = client
	j.initialized = true

	return nil
}

// Validate checks if the Jira integration is properly configured
func (j *JiraIntegration) Validate() error {
	if !j.initialized {
		return errors.New("integration not initialized")
	}

	if j.BaseURL == "" {
		return errors.New("jira base URL is required")
	}

	if j.Username == "" {
		return errors.New("jira username is required")
	}

	if j.APIToken == "" {
		return errors.New("jira API token is required")
	}

	return nil
}

// GetType returns the type of the integration
func (j *JiraIntegration) GetType() string {
	return "jira"
}

// GetSchema returns the configuration schema for Jira integration
func (j *JiraIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "jira",
		Name:        "Jira",
		Description: "Connect to Jira to track issues, work items, and project management",
		Category:    integrations.IntegrationCategoryProjectMgmt,
		Icon:        "jira",
		Fields: []integrations.IntegrationField{
			{
				Name:        "baseURL",
				Label:       "Jira Base URL",
				Type:        "url",
				Required:    true,
				Description: "Your Jira instance URL",
				Placeholder: "https://yourcompany.atlassian.net",
				Validation: &integrations.FieldValidation{
					Pattern:      "^https?://.*",
					ErrorMessage: "Must be a valid URL",
				},
			},
			{
				Name:        "username",
				Label:       "Username",
				Type:        "text",
				Required:    true,
				Description: "Your Jira username or email",
				Placeholder: "your-email@company.com",
				Validation: &integrations.FieldValidation{
					MinLength:    1,
					ErrorMessage: "Username is required",
				},
			},
			{
				Name:        "projectKeys",
				Label:       "Project Keys",
				Type:        "multiselect",
				Required:    false,
				Description: "Specific Jira project keys to monitor (optional)",
				Placeholder: "Select project keys",
			},
		},
		Credentials: []integrations.IntegrationCredential{
			{
				Name:        "apiToken",
				Label:       "API Token",
				Type:        "token",
				Required:    true,
				Description: "Jira API token for authentication",
				Placeholder: "Your API token",
				Validation: &integrations.FieldValidation{
					MinLength:    20,
					ErrorMessage: "API token is required",
				},
			},
		},
	}
}

// SetDryRun sets the dry run mode for the integration
func (j *JiraIntegration) SetDryRun(dryRun bool) {
	j.dryRun = dryRun
}

// GetAssignedIssues fetches issues assigned to the user
func (j *JiraIntegration) GetAssignedIssues(ctx context.Context) ([]JiraIssue, error) {
	if err := j.Validate(); err != nil {
		return nil, err
	}

	// JQL query to find issues assigned to the current user
	jql := "assignee = currentUser() AND resolution = Unresolved ORDER BY updated DESC"

	// Add project filter if specified
	if len(j.ProjectKeys) > 0 {
		projectClause := fmt.Sprintf("project in (%s)", strings.Join(j.ProjectKeys, ", "))
		jql = fmt.Sprintf("%s AND %s", jql, projectClause)
	}

	// Search for issues
	options := &jira.SearchOptions{
		MaxResults: 100,
		Fields:     []string{"summary", "description", "status", "priority", "assignee", "reporter", "created", "updated", "project", "issuetype", "labels", "comment"},
	}

	issues, _, err := j.client.Issue.Search(jql, options)
	if err != nil {
		return nil, fmt.Errorf("failed to search for assigned issues: %w", err)
	}

	return j.convertToJiraIssues(issues), nil
}

// GetReportedIssues fetches issues reported by the user
func (j *JiraIntegration) GetReportedIssues(ctx context.Context) ([]JiraIssue, error) {
	if err := j.Validate(); err != nil {
		return nil, err
	}

	// JQL query to find issues reported by the current user
	jql := "reporter = currentUser() AND resolution = Unresolved ORDER BY updated DESC"

	// Add project filter if specified
	if len(j.ProjectKeys) > 0 {
		projectClause := fmt.Sprintf("project in (%s)", strings.Join(j.ProjectKeys, ", "))
		jql = fmt.Sprintf("%s AND %s", jql, projectClause)
	}

	// Search for issues
	options := &jira.SearchOptions{
		MaxResults: 100,
		Fields:     []string{"summary", "description", "status", "priority", "assignee", "reporter", "created", "updated", "project", "issuetype", "labels", "comment"},
	}

	issues, _, err := j.client.Issue.Search(jql, options)
	if err != nil {
		return nil, fmt.Errorf("failed to search for reported issues: %w", err)
	}

	return j.convertToJiraIssues(issues), nil
}

// GetWatchedIssues fetches issues watched by the user
func (j *JiraIntegration) GetWatchedIssues(ctx context.Context) ([]JiraIssue, error) {
	if err := j.Validate(); err != nil {
		return nil, err
	}

	// JQL query to find issues being watched by the current user
	jql := "watcher = currentUser() AND resolution = Unresolved ORDER BY updated DESC"

	// Add project filter if specified
	if len(j.ProjectKeys) > 0 {
		projectClause := fmt.Sprintf("project in (%s)", strings.Join(j.ProjectKeys, ", "))
		jql = fmt.Sprintf("%s AND %s", jql, projectClause)
	}

	// Search for issues
	options := &jira.SearchOptions{
		MaxResults: 100,
		Fields:     []string{"summary", "description", "status", "priority", "assignee", "reporter", "created", "updated", "project", "issuetype", "labels", "comment"},
	}

	issues, _, err := j.client.Issue.Search(jql, options)
	if err != nil {
		return nil, fmt.Errorf("failed to search for watched issues: %w", err)
	}

	return j.convertToJiraIssues(issues), nil
}

// GetRecentlyUpdatedIssues fetches issues that were recently updated in the user's projects
func (j *JiraIntegration) GetRecentlyUpdatedIssues(ctx context.Context, daysAgo int) ([]JiraIssue, error) {
	if err := j.Validate(); err != nil {
		return nil, err
	}

	// Calculate the date for the JQL query
	since := time.Now().AddDate(0, 0, -daysAgo).Format("2006-01-02")

	// JQL query to find recently updated issues
	jql := fmt.Sprintf("updated >= %s ORDER BY updated DESC", since)

	// Add project filter if specified
	if len(j.ProjectKeys) > 0 {
		projectClause := fmt.Sprintf("project in (%s)", strings.Join(j.ProjectKeys, ", "))
		jql = fmt.Sprintf("%s AND %s", jql, projectClause)
	}

	// Search for issues
	options := &jira.SearchOptions{
		MaxResults: 100,
		Fields:     []string{"summary", "description", "status", "priority", "assignee", "reporter", "created", "updated", "project", "issuetype", "labels", "comment"},
	}

	issues, _, err := j.client.Issue.Search(jql, options)
	if err != nil {
		return nil, fmt.Errorf("failed to search for recently updated issues: %w", err)
	}

	return j.convertToJiraIssues(issues), nil
}

// GetStatusChanges fetches recent status changes for issues in user's projects
func (j *JiraIntegration) GetStatusChanges(ctx context.Context, daysAgo int) ([]StatusChange, error) {
	if err := j.Validate(); err != nil {
		return nil, err
	}

	// First, get recently updated issues
	issues, err := j.GetRecentlyUpdatedIssues(ctx, daysAgo)
	if err != nil {
		return nil, err
	}

	statusChanges := []StatusChange{}

	// For each issue, get the changelog to find status changes
	for _, issue := range issues {
		issueWithChangelog, _, err := j.client.Issue.Get(issue.Key, &jira.GetQueryOptions{
			Expand: "changelog",
		})

		if err != nil {
			continue
		}

		// Look for status changes in the changelog
		for _, history := range issueWithChangelog.Changelog.Histories {
			historyTime, _ := time.Parse("2006-01-02T15:04:05.999-0700", history.Created)

			// Skip if the change is older than daysAgo
			if time.Since(historyTime).Hours() > float64(daysAgo*24) {
				continue
			}

			for _, item := range history.Items {
				if item.Field == "status" {
					statusChanges = append(statusChanges, StatusChange{
						IssueID:   issue.ID,
						IssueKey:  issue.Key,
						Summary:   issue.Summary,
						OldStatus: item.FromString,
						NewStatus: item.ToString,
						ChangedBy: history.Author.DisplayName,
						ChangedAt: historyTime,
						URL:       fmt.Sprintf("%s/browse/%s", j.BaseURL, issue.Key),
					})
				}
			}
		}
	}

	return statusChanges, nil
}

// GetMentions fetches comments that mention the user
func (j *JiraIntegration) GetMentions(ctx context.Context, daysAgo int) ([]Comment, error) {
	if err := j.Validate(); err != nil {
		return nil, err
	}

	// First, get issues that might have mentions (assigned, reported, watched)
	assignedIssues, err := j.GetAssignedIssues(ctx)
	if err != nil {
		return nil, err
	}

	watchedIssues, err := j.GetWatchedIssues(ctx)
	if err != nil {
		return nil, err
	}

	recentIssues, err := j.GetRecentlyUpdatedIssues(ctx, daysAgo)
	if err != nil {
		return nil, err
	}

	// Combine all issues into a map to remove duplicates
	issueMap := make(map[string]JiraIssue)
	for _, issue := range assignedIssues {
		issueMap[issue.Key] = issue
	}
	for _, issue := range watchedIssues {
		issueMap[issue.Key] = issue
	}
	for _, issue := range recentIssues {
		issueMap[issue.Key] = issue
	}

	// Look for mentions in comments
	mentions := []Comment{}
	for _, issue := range issueMap {
		issue, _, err := j.client.Issue.Get(issue.Key, &jira.GetQueryOptions{
			Expand: "comments",
		})
		if err != nil {
			continue
		}

		for _, comment := range issue.Fields.Comments.Comments {
			// Check if the comment mentions the user
			if strings.Contains(comment.Body, fmt.Sprintf("[~%s]", j.Username)) ||
				strings.Contains(comment.Body, fmt.Sprintf("@%s", j.Username)) {

				// It seems comment.Created is a string, not a pointer to jira.Time
				createdAt, _ := time.Parse("2006-01-02T15:04:05.999-0700", comment.Created)

				// Skip if the comment is older than daysAgo
				if time.Since(createdAt).Hours() > float64(daysAgo*24) {
					continue
				}

				mentions = append(mentions, Comment{
					ID:        comment.ID,
					Body:      comment.Body,
					CreatedAt: createdAt,
					Author:    comment.Author.DisplayName,
					URL:       fmt.Sprintf("%s/browse/%s?focusedCommentId=%s", j.BaseURL, issue.Key, comment.ID),
				})
			}
		}
	}

	return mentions, nil
}

// GetUserWorklog fetches work logged by the user within the time period
func (j *JiraIntegration) GetUserWorklog(ctx context.Context, daysAgo int) ([]WorklogEntry, error) {
	if err := j.Validate(); err != nil {
		return nil, err
	}

	// Get issues where user might have logged work
	assignedIssues, err := j.GetAssignedIssues(ctx)
	if err != nil {
		return nil, err
	}

	worklogEntries := []WorklogEntry{}
	cutoffTime := time.Now().AddDate(0, 0, -daysAgo)

	for _, issue := range assignedIssues {
		worklogs, _, err := j.client.Issue.GetWorklogs(issue.Key)
		if err != nil {
			continue
		}

		for _, worklog := range worklogs.Worklogs {
			// Skip if not created by the current user
			if worklog.Author.Name != j.Username {
				continue
			}

			// Use the actual time value from jira.Time
			createdAt := time.Time(*worklog.Created)

			// Skip if older than cutoff
			if createdAt.Before(cutoffTime) {
				continue
			}

			worklogEntries = append(worklogEntries, WorklogEntry{
				ID:               worklog.ID,
				IssueID:          issue.ID,
				IssueKey:         issue.Key,
				Author:           worklog.Author.DisplayName,
				TimeSpent:        worklog.TimeSpent,
				TimeSpentSeconds: worklog.TimeSpentSeconds,
				Comment:          worklog.Comment,
				CreatedAt:        createdAt,
				URL:              fmt.Sprintf("%s/browse/%s?focusedWorklogId=%s", j.BaseURL, issue.Key, worklog.ID),
			})
		}
	}

	return worklogEntries, nil
}

// GetJiraNotifications fetches user notifications
func (j *JiraIntegration) GetJiraNotifications(ctx context.Context, onlyUnread bool) ([]Notification, error) {
	if err := j.Validate(); err != nil {
		return nil, err
	}

	// Note: This is a custom API endpoint, which may vary based on Jira version
	// Unfortunately, the official Jira API doesn't have a notifications endpoint
	// This is a placeholder for a custom API call

	req, err := j.client.NewRequest("GET", "/rest/api/2/myself/notification", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create notification request: %w", err)
	}

	// Add query param for unread
	if onlyUnread {
		q := req.URL.Query()
		q.Add("onlyUnread", "true")
		req.URL.RawQuery = q.Encode()
	}

	var notificationResponse struct {
		Notifications []struct {
			ID        string    `json:"id"`
			Title     string    `json:"title"`
			Content   string    `json:"content"`
			CreatedAt time.Time `json:"created"`
			IsRead    bool      `json:"read"`
			URL       string    `json:"url"`
		} `json:"notifications"`
	}

	resp, err := j.client.Do(req, &notificationResponse)
	if err != nil {
		// If the API isn't available, we'll return a placeholder
		// In a real implementation, you'd need to handle this based on your Jira version
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return []Notification{}, nil
		}
		return nil, fmt.Errorf("failed to fetch notifications: %w", err)
	}

	notifications := []Notification{}
	for _, n := range notificationResponse.Notifications {
		notifications = append(notifications, Notification{
			ID:        n.ID,
			Title:     n.Title,
			Content:   n.Content,
			CreatedAt: n.CreatedAt,
			IsRead:    n.IsRead,
			URL:       n.URL,
		})
	}

	return notifications, nil
}

// GetActiveSprints fetches active sprints for the user's teams/boards
func (j *JiraIntegration) GetActiveSprints(ctx context.Context) ([]Sprint, error) {
	if err := j.Validate(); err != nil {
		return nil, err
	}

	// First, get all boards for the configured projects
	boards := []jira.Board{}

	for _, projectKey := range j.ProjectKeys {
		boardOptions := &jira.BoardListOptions{
			ProjectKeyOrID: projectKey,
		}

		projectBoards, _, err := j.client.Board.GetAllBoards(boardOptions)
		if err != nil {
			continue
		}

		boards = append(boards, projectBoards.Values...)
	}

	// Then get active sprints for each board
	activeSprints := []Sprint{}

	for _, board := range boards {
		// Note: The go-jira library doesn't have a GetAllSprintsOptions parameter
		// We'll need to filter active sprints after retrieving them
		sprints, _, err := j.client.Board.GetAllSprints(fmt.Sprintf("%d", board.ID))
		if err != nil {
			continue
		}

		// Handle time fields correctly when they're pointers to time.Time
		var startDate, endDate, completeDate time.Time
		for _, sprint := range sprints {
			// Skip sprints that aren't active
			if sprint.State != "active" {
				continue
			}

			if sprint.StartDate != nil {
				startDate = *sprint.StartDate
			}

			if sprint.EndDate != nil {
				endDate = *sprint.EndDate
			}

			if sprint.CompleteDate != nil {
				completeDate = *sprint.CompleteDate
			}

			activeSprints = append(activeSprints, Sprint{
				ID:           sprint.ID,
				Name:         sprint.Name,
				State:        sprint.State,
				StartDate:    startDate,
				EndDate:      endDate,
				CompleteDate: completeDate,
				BoardID:      board.ID,
			})
		}
	}
	return activeSprints, nil
}

// GetIssueDetail fetches detailed information about a specific issue
func (j *JiraIntegration) GetIssueDetail(ctx context.Context, issueKey string) (*JiraIssue, error) {
	if err := j.Validate(); err != nil {
		return nil, err
	}

	issue, _, err := j.client.Issue.Get(issueKey, &jira.GetQueryOptions{
		Expand: "changelog,comments",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get issue details: %w", err)
	}

	jiraIssues := j.convertToJiraIssues([]jira.Issue{*issue})
	if len(jiraIssues) == 0 {
		return nil, fmt.Errorf("failed to convert issue: %s", issueKey)
	}

	// Comments should already be in the issue if we expanded "comments"
	if issue.Fields.Comments != nil {
		jiraComments := []Comment{}
		for _, comment := range issue.Fields.Comments.Comments {
			// It seems comment.Created is a string, not a pointer to jira.Time
			createdAt, _ := time.Parse("2006-01-02T15:04:05.999-0700", comment.Created)
			jiraComments = append(jiraComments, Comment{
				ID:        comment.ID,
				Body:      comment.Body,
				CreatedAt: createdAt,
				Author:    comment.Author.DisplayName,
				URL:       fmt.Sprintf("%s/browse/%s?focusedCommentId=%s", j.BaseURL, issueKey, comment.ID),
			})
		}
		jiraIssues[0].Comments = jiraComments
	}

	return &jiraIssues[0], nil
}

// Helper function to convert Jira API issues to our JiraIssue format
func (j *JiraIntegration) convertToJiraIssues(issues []jira.Issue) []JiraIssue {
	result := []JiraIssue{}

	for _, issue := range issues {
		// Use the actual time values from jira.Time
		createdAt := time.Time(issue.Fields.Created)
		updatedAt := time.Time(issue.Fields.Updated)

		// Get assignee
		assignee := ""
		if issue.Fields.Assignee != nil {
			assignee = issue.Fields.Assignee.DisplayName
		}

		// Get reporter
		reporter := ""
		if issue.Fields.Reporter != nil {
			reporter = issue.Fields.Reporter.DisplayName
		}

		// Get labels
		labels := []string{}
		if issue.Fields.Labels != nil {
			labels = issue.Fields.Labels
		}

		// Get status
		status := ""
		if issue.Fields.Status != nil {
			status = issue.Fields.Status.Name
		}

		// Get priority
		priority := ""
		if issue.Fields.Priority != nil {
			priority = issue.Fields.Priority.Name
		}

		// Get issue type - note that Type field is not a pointer in the jira library
		issueType := ""
		if issue.Fields.Type.Name != "" {
			issueType = issue.Fields.Type.Name
		}

		result = append(result, JiraIssue{
			ID:          issue.ID,
			Key:         issue.Key,
			Summary:     issue.Fields.Summary,
			Description: issue.Fields.Description,
			URL:         fmt.Sprintf("%s/browse/%s", j.BaseURL, issue.Key),
			Status:      status,
			Priority:    priority,
			Assignee:    assignee,
			Reporter:    reporter,
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
			Project:     issue.Fields.Project.Key,
			IssueType:   issueType,
			Labels:      labels,
			Comments:    []Comment{}, // Comments are fetched separately
		})
	}

	return result
}

// NewJiraIntegration creates a new Jira integration instance
func NewJiraIntegration(name string) *JiraIntegration {
	return &JiraIntegration{
		Name: name,
	}
}

// Interface implementations

// GetUsers implements the Integration interface
func (j *JiraIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	if j.dryRun {
		return fakergenerator.GenerateFakeUsers(5), nil
	}
	// Implementation would fetch real Jira users
	return []integrations.GenericUser{}, nil
}

// GetIssues implements the Integration interface
func (j *JiraIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	if j.dryRun {
		return fakergenerator.GenerateFakeIssues(10, "jira"), nil
	}
	// Implementation would fetch real Jira issues
	issues, err := j.GetAssignedIssues(ctx)
	if err != nil {
		return nil, err
	}
	// Convert to generic issues
	result := make([]integrations.GenericIssue, len(issues))
	for i, issue := range issues {
		result[i] = j.ToGenericIssue(issue)
	}
	return result, nil
}

// GetPullRequests implements the Integration interface
func (j *JiraIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	if j.dryRun {
		return fakergenerator.GenerateFakePullRequests(3, "jira"), nil
	}
	// Jira doesn't have pull requests
	return []integrations.GenericPullRequest{}, nil
}

// GetWorkItems implements the Integration interface
func (j *JiraIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	if j.dryRun {
		return fakergenerator.GenerateFakeWorkItems(10, "jira"), nil
	}
	// Implementation would fetch real Jira work items
	return []integrations.GenericWorkItem{}, nil
}

// GetNotifications implements the Integration interface for generic notifications
func (j *JiraIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	if j.dryRun {
		return fakergenerator.GenerateFakeNotifications(5, "jira"), nil
	}

	// Get Jira-specific notifications and convert them to generic format
	jiraNotifs, err := j.getJiraNotifications(ctx, false)
	if err != nil {
		return nil, err
	}

	// Convert to generic notifications
	result := make([]integrations.GenericNotification, len(jiraNotifs))
	for i, notif := range jiraNotifs {
		result[i] = integrations.GenericNotification{
			ID:        notif.ID,
			Type:      "jira_notification",
			Title:     notif.Title,
			Content:   notif.Content,
			CreatedAt: notif.CreatedAt.Format(time.RFC3339),
			URL:       notif.URL,
			IsRead:    notif.IsRead,
			Source:    "jira",
		}
	}

	return result, nil
}

// getJiraNotifications is the renamed original GetNotifications
func (j *JiraIntegration) getJiraNotifications(ctx context.Context, onlyUnread bool) ([]Notification, error) {
	return j.GetJiraNotifications(ctx, onlyUnread)
}

// GetMessages implements the Integration interface
func (j *JiraIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	if j.dryRun {
		return fakergenerator.GenerateFakeMessages(5, "jira"), nil
	}
	// Jira doesn't have messages
	return []integrations.GenericMessage{}, nil
}

// GetChannels implements the Integration interface
func (j *JiraIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	if j.dryRun {
		return fakergenerator.GenerateFakeChannels(3, "jira"), nil
	}
	// Jira doesn't have channels
	return []integrations.GenericChannel{}, nil
}

// GetDefaultSettings returns default settings for Jira integration
func (j *JiraIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "4h", // Jira updates less frequently
		Enabled:        true,
		CustomSettings: make(map[string]interface{}),
	}
}

// GetSettingsSchema returns the schema for Jira-specific settings
func (j *JiraIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
	return integrations.IntegrationSettingsSchema{
		DefaultFetchInterval: "4h",
		FetchIntervalOptions: []integrations.FetchIntervalOption{
			{Value: "1h", Label: "Every hour"},
			{Value: "2h", Label: "Every 2 hours"},
			{Value: "4h", Label: "Every 4 hours"},
			{Value: "8h", Label: "Every 8 hours"},
			{Value: "12h", Label: "Every 12 hours"},
			{Value: "24h", Label: "Daily"},
		},
		CustomFields: []integrations.IntegrationSettingsField{
			{
				Name:        "includeSubtasks",
				Label:       "Include Subtasks",
				Type:        "boolean",
				Required:    false,
				Description: "Include subtasks in issue fetching",
				Default:     true,
			},
		},
	}
}

// ValidateSettings validates Jira-specific settings
func (j *JiraIntegration) ValidateSettings(settings map[string]interface{}) error {
	if includeSubtasks, ok := settings["includeSubtasks"]; ok {
		if _, isBool := includeSubtasks.(bool); !isBool {
			return errors.New("includeSubtasks must be a boolean")
		}
	}
	return nil
}

// GetActions returns the list of actions supported by Jira integration
func (j *JiraIntegration) GetActions() []integrations.IntegrationAction {
	return []integrations.IntegrationAction{
		{
			ID:          "create_task",
			Name:        "Create Task",
			Description: "Create a new Jira task/issue",
			Category:    "create",
			EntityTypes: []string{"GenericNotification", "GenericMessage"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "project_key",
					Label:       "Project Key",
					Type:        "text",
					Required:    true,
					Description: "Jira project key (e.g., PROJ)",
				},
				{
					Name:        "summary",
					Label:       "Summary",
					Type:        "text",
					Required:    true,
					Description: "Task summary/title",
				},
				{
					Name:        "description",
					Label:       "Description",
					Type:        "textarea",
					Required:    false,
					Description: "Task description",
				},
				{
					Name:        "issue_type",
					Label:       "Issue Type",
					Type:        "select",
					Required:    false,
					Description: "Issue type",
					Default:     "Task",
					Options: []integrations.FieldOption{
						{Value: "Task", Label: "Task"},
						{Value: "Bug", Label: "Bug"},
						{Value: "Story", Label: "Story"},
					},
				},
			},
		},
		{
			ID:          "add_comment",
			Name:        "Add Comment",
			Description: "Add a comment to a Jira issue",
			Category:    "update",
			EntityTypes: []string{"GenericIssue", "GenericWorkItem"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "issue_key",
					Label:       "Issue Key",
					Type:        "text",
					Required:    true,
					Description: "Jira issue key (e.g., PROJ-123)",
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
			ID:          "update_task_status",
			Name:        "Update Task Status",
			Description: "Update the status of a Jira task",
			Category:    "update",
			EntityTypes: []string{"GenericIssue", "GenericWorkItem"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "issue_key",
					Label:       "Issue Key",
					Type:        "text",
					Required:    true,
					Description: "Jira issue key (e.g., PROJ-123)",
				},
				{
					Name:        "status",
					Label:       "Status",
					Type:        "text",
					Required:    true,
					Description: "New status name (e.g., 'In Progress', 'Done')",
				},
			},
		},
	}
}

// ExecuteAction executes an action for Jira integration
func (j *JiraIntegration) ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*integrations.ActionResult, error) {
	if err := j.Validate(); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Integration not validated: %v", err),
		}, nil
	}

	if j.dryRun {
		return &integrations.ActionResult{
			Success: true,
			Message: fmt.Sprintf("[DRY RUN] Would execute action '%s'", actionID),
			Data:    map[string]interface{}{"action": actionID, "params": params},
		}, nil
	}

	switch actionID {
	case "create_task":
		return j.createTask(ctx, params)
	case "add_comment":
		return j.addComment(ctx, params)
	case "update_task_status":
		return j.updateTaskStatus(ctx, params)
	default:
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown action: %s", actionID),
		}, nil
	}
}

// createTask creates a new Jira task
func (j *JiraIntegration) createTask(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	projectKey, _ := params["project_key"].(string)
	summary, _ := params["summary"].(string)

	if projectKey == "" || summary == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "project_key and summary are required",
		}, nil
	}

	issueType := "Task"
	if it, ok := params["issue_type"].(string); ok && it != "" {
		issueType = it
	}

	issue := &jira.Issue{
		Fields: &jira.IssueFields{
			Project: jira.Project{Key: projectKey},
			Summary: summary,
			Type:    jira.IssueType{Name: issueType},
		},
	}

	if desc, ok := params["description"].(string); ok && desc != "" {
		issue.Fields.Description = desc
	}

	createdIssue, resp, err := j.client.Issue.CreateWithContext(ctx, issue)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create issue: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	return &integrations.ActionResult{
		Success:   true,
		Message:   fmt.Sprintf("Task %s created successfully", createdIssue.Key),
		EntityID:  createdIssue.Key,
		EntityURL: fmt.Sprintf("%s/browse/%s", j.BaseURL, createdIssue.Key),
		Data: map[string]interface{}{
			"key": createdIssue.Key,
			"id":  createdIssue.ID,
		},
	}, nil
}

// addComment adds a comment to a Jira issue
func (j *JiraIntegration) addComment(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	issueKey, _ := params["issue_key"].(string)
	body, _ := params["body"].(string)

	if issueKey == "" || body == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "issue_key and body are required",
		}, nil
	}

	comment := &jira.Comment{Body: body}
	addedComment, resp, err := j.client.Issue.AddCommentWithContext(ctx, issueKey, comment)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to add comment: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	return &integrations.ActionResult{
		Success:  true,
		Message:  "Comment added successfully",
		EntityID: addedComment.ID,
	}, nil
}

// updateTaskStatus updates the status of a Jira task
func (j *JiraIntegration) updateTaskStatus(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	issueKey, _ := params["issue_key"].(string)
	status, _ := params["status"].(string)

	if issueKey == "" || status == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "issue_key and status are required",
		}, nil
	}

	transitions, resp, err := j.client.Issue.GetTransitionsWithContext(ctx, issueKey)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to get transitions: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	var transitionID string
	for _, t := range transitions {
		if t.Name == status {
			transitionID = t.ID
			break
		}
	}

	if transitionID == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("status '%s' not found in available transitions", status),
		}, nil
	}

	resp, err = j.client.Issue.DoTransitionWithContext(ctx, issueKey, transitionID)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to update status: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	return &integrations.ActionResult{
		Success: true,
		Message: fmt.Sprintf("Task status updated to '%s' successfully", status),
	}, nil
}

func init() {
	// Register this integration with the registry
	integrations.RegisterIntegration("jira", &JiraIntegration{})
}
