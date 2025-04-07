package integrations

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestJiraIntegration runs tests for the Jira integration
// To run this test, you need to set the following environment variables:
// - JIRA_BASE_URL: Your Jira instance URL (e.g., "https://your-domain.atlassian.net")
// - JIRA_USERNAME: Your Jira username (usually your email)
// - JIRA_API_TOKEN: Your Jira API token
// - JIRA_PROJECT_KEY: A project key to test with (e.g., "PROJ")
func TestJiraIntegration(t *testing.T) {
	// Skip test if running in CI without credentials
	baseURL := os.Getenv("JIRA_BASE_URL")
	username := os.Getenv("JIRA_USERNAME")
	apiToken := os.Getenv("JIRA_API_TOKEN")
	projectKey := os.Getenv("JIRA_PROJECT_KEY")

	if baseURL == "" || username == "" || apiToken == "" {
		t.Skip("Skipping Jira integration test: JIRA_BASE_URL, JIRA_USERNAME or JIRA_API_TOKEN not set")
	}

	if projectKey == "" {
		projectKey = "TEST" // Default test project, change as needed
	}

	// Create a new Jira integration
	jira := NewJiraIntegration("Jira Test")

	// Test initialization
	t.Run("Initialize", func(t *testing.T) {
		err := jira.Initialize(map[string]interface{}{
			"baseURL":     baseURL,
			"username":    username,
			"apiToken":    apiToken,
			"projectKeys": []string{projectKey},
		})

		if err != nil {
			t.Fatalf("Failed to initialize Jira integration: %v", err)
		}

		// Verify initialization
		if jira.BaseURL != baseURL {
			t.Errorf("Base URL not set correctly")
		}

		if jira.Username != username {
			t.Errorf("Username not set correctly")
		}

		if jira.APIToken != apiToken {
			t.Errorf("API token not set correctly")
		}

		if len(jira.ProjectKeys) != 1 || jira.ProjectKeys[0] != projectKey {
			t.Errorf("Project keys not set correctly")
		}
	})

	// Test validation
	t.Run("Validate", func(t *testing.T) {
		err := jira.Validate()
		if err != nil {
			t.Errorf("Validation failed: %v", err)
		}

		// Test with invalid config
		invalidJira := NewJiraIntegration("Invalid")
		if err := invalidJira.Validate(); err == nil {
			t.Errorf("Expected validation to fail for uninitialized integration")
		}
	})

	// Test GetType and GetName
	t.Run("GetType", func(t *testing.T) {
		if jira.GetType() != "jira" {
			t.Errorf("GetType returned %s, expected 'jira'", jira.GetType())
		}
	})

	t.Run("GetName", func(t *testing.T) {
		if jira.GetName() != "Jira Test" {
			t.Errorf("GetName returned %s, expected 'Jira Test'", jira.GetName())
		}
	})

	// Create a context with timeout for API calls
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Test API methods
	t.Run("GetAssignedIssues", func(t *testing.T) {
		issues, err := jira.GetAssignedIssues(ctx)
		if err != nil {
			t.Errorf("Error fetching assigned issues: %v", err)
		}
		t.Logf("Found %d assigned issues", len(issues))
	})

	t.Run("GetReportedIssues", func(t *testing.T) {
		issues, err := jira.GetReportedIssues(ctx)
		if err != nil {
			t.Errorf("Error fetching reported issues: %v", err)
		}
		t.Logf("Found %d reported issues", len(issues))
	})

	t.Run("GetWatchedIssues", func(t *testing.T) {
		issues, err := jira.GetWatchedIssues(ctx)
		if err != nil {
			t.Errorf("Error fetching watched issues: %v", err)
		}
		t.Logf("Found %d watched issues", len(issues))
	})

	t.Run("GetRecentlyUpdatedIssues", func(t *testing.T) {
		issues, err := jira.GetRecentlyUpdatedIssues(ctx, 7) // Last 7 days
		if err != nil {
			t.Errorf("Error fetching recently updated issues: %v", err)
		}
		t.Logf("Found %d recently updated issues", len(issues))
	})

	t.Run("GetStatusChanges", func(t *testing.T) {
		changes, err := jira.GetStatusChanges(ctx, 7) // Last 7 days
		if err != nil {
			t.Errorf("Error fetching status changes: %v", err)
		}
		t.Logf("Found %d status changes", len(changes))
	})

	t.Run("GetMentions", func(t *testing.T) {
		mentions, err := jira.GetMentions(ctx, 7) // Last 7 days
		if err != nil {
			t.Errorf("Error fetching mentions: %v", err)
		}
		t.Logf("Found %d mentions", len(mentions))
	})

	t.Run("GetUserWorklog", func(t *testing.T) {
		worklog, err := jira.GetUserWorklog(ctx, 7) // Last 7 days
		if err != nil {
			t.Errorf("Error fetching worklog: %v", err)
		}
		t.Logf("Found %d worklog entries", len(worklog))
	})

	t.Run("GetNotifications", func(t *testing.T) {
		notifications, err := jira.GetNotifications(ctx, true) // Only unread
		if err != nil {
			t.Errorf("Error fetching notifications: %v", err)
		}
		t.Logf("Found %d unread notifications", len(notifications))
	})

	t.Run("GetActiveSprints", func(t *testing.T) {
		sprints, err := jira.GetActiveSprints(ctx)
		if err != nil {
			t.Errorf("Error fetching active sprints: %v", err)
		}
		t.Logf("Found %d active sprints", len(sprints))
	})

	// This test needs a specific issue to test against
	// Only run it if there's at least one assigned issue
	t.Run("Issue-Specific Tests", func(t *testing.T) {
		assignedIssues, err := jira.GetAssignedIssues(ctx)
		if err != nil {
			t.Errorf("Error fetching assigned issues: %v", err)
			return
		}

		if len(assignedIssues) == 0 {
			t.Skip("Skipping issue-specific tests: No assigned issues found")
			return
		}

		testIssue := assignedIssues[0]
		t.Logf("Testing with issue %s", testIssue.Key)

		t.Run("GetIssueDetail", func(t *testing.T) {
			issueDetail, err := jira.GetIssueDetail(ctx, testIssue.Key)
			if err != nil {
				t.Errorf("Error fetching issue detail: %v", err)
			}
			if issueDetail == nil {
				t.Error("Issue detail is nil")
			} else {
				t.Logf("Got details for issue: %s - %s", issueDetail.Key, issueDetail.Summary)
			}
		})
	})

	// Test mock Jira integration
	t.Run("TestMockJiraIntegration", func(t *testing.T) {
		// This is a simple mock test that doesn't require real Jira credentials
		jira := NewJiraIntegration("Mock Jira")

		// Test initialization with missing required fields
		err := jira.Initialize(map[string]interface{}{})
		if err == nil {
			t.Error("Expected error for missing baseURL, got nil")
		}

		err = jira.Initialize(map[string]interface{}{
			"baseURL": "https://mock-jira.atlassian.net",
		})
		if err == nil {
			t.Error("Expected error for missing username, got nil")
		}

		err = jira.Initialize(map[string]interface{}{
			"baseURL":  "https://mock-jira.atlassian.net",
			"username": "mock-user",
		})
		if err == nil {
			t.Error("Expected error for missing apiToken, got nil")
		}

		// Successful mock initialization
		err = jira.Initialize(map[string]interface{}{
			"baseURL":  "https://mock-jira.atlassian.net",
			"username": "mock-user@example.com",
			"apiToken": "mock-token",
		})
		if err != nil {
			t.Errorf("Failed to initialize with mock data: %v", err)
		}

		// Validate type and name
		if jira.GetType() != "jira" {
			t.Errorf("GetType returned %s, expected 'jira'", jira.GetType())
		}

		if jira.GetName() != "Mock Jira" {
			t.Errorf("GetName returned %s, expected 'Mock Jira'", jira.GetName())
		}
	})
}
