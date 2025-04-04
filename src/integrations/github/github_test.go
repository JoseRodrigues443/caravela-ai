package integrations

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestGitHubIntegration runs tests for the GitHub integration
// To run this test, you need to set the following environment variables:
// - GITHUB_TOKEN: A valid GitHub personal access token with appropriate permissions
// - GITHUB_USERNAME: Your GitHub username
// - GITHUB_REPO: A repository to test with (format: "owner/repo")
func TestGitHubIntegration(t *testing.T) {
	// Skip test if running in CI without credentials
	token := os.Getenv("GITHUB_TOKEN")
	username := os.Getenv("GITHUB_USERNAME")
	testRepo := os.Getenv("GITHUB_REPO")

	if token == "" || username == "" {
		t.Skip("Skipping GitHub integration test: GITHUB_TOKEN or GITHUB_USERNAME not set")
	}

	if testRepo == "" {
		testRepo = "caravela-ai/integrations" // Default test repo, change as needed
	}

	// Create a new GitHub integration
	github := NewGitHubIntegration("GitHub Test")

	// Test initialization
	t.Run("Initialize", func(t *testing.T) {
		err := github.Initialize(map[string]interface{}{
			"token":        token,
			"username":     username,
			"repositories": []string{testRepo},
		})

		if err != nil {
			t.Fatalf("Failed to initialize GitHub integration: %v", err)
		}

		// Verify initialization
		if github.Token != token {
			t.Errorf("Token not set correctly")
		}

		if github.Username != username {
			t.Errorf("Username not set correctly")
		}

		if len(github.Repositories) != 1 || github.Repositories[0] != testRepo {
			t.Errorf("Repositories not set correctly")
		}
	})

	// Test validation
	t.Run("Validate", func(t *testing.T) {
		err := github.Validate()
		if err != nil {
			t.Errorf("Validation failed: %v", err)
		}

		// Test with invalid config
		invalidGithub := NewGitHubIntegration("Invalid")
		if err := invalidGithub.Validate(); err == nil {
			t.Errorf("Expected validation to fail for uninitialized integration")
		}
	})

	// Test GetType and GetName
	t.Run("GetType", func(t *testing.T) {
		if github.GetType() != "github" {
			t.Errorf("GetType returned %s, expected 'github'", github.GetType())
		}
	})

	t.Run("GetName", func(t *testing.T) {
		if github.GetName() != "GitHub Test" {
			t.Errorf("GetName returned %s, expected 'GitHub Test'", github.GetName())
		}
	})

	// Create a context with timeout for API calls
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Test API methods (these may fail if the user doesn't have the right data)
	t.Run("GetPullRequestsNeedingReview", func(t *testing.T) {
		prs, err := github.GetPullRequestsNeedingReview(ctx)
		if err != nil {
			t.Errorf("Error fetching PRs needing review: %v", err)
		}
		t.Logf("Found %d PRs needing review", len(prs))
	})

	t.Run("GetUserPullRequests", func(t *testing.T) {
		prs, err := github.GetUserPullRequests(ctx)
		if err != nil {
			t.Errorf("Error fetching user PRs: %v", err)
		}
		t.Logf("Found %d user PRs", len(prs))
	})

	t.Run("GetAssignedIssues", func(t *testing.T) {
		issues, err := github.GetAssignedIssues(ctx)
		if err != nil {
			t.Errorf("Error fetching assigned issues: %v", err)
		}
		t.Logf("Found %d assigned issues", len(issues))
	})

	t.Run("GetMentions", func(t *testing.T) {
		mentions, err := github.GetMentions(ctx)
		if err != nil {
			t.Errorf("Error fetching mentions: %v", err)
		}
		t.Logf("Found %d mentions", len(mentions))
	})

	t.Run("GetSecurityAlerts", func(t *testing.T) {
		alerts, err := github.GetSecurityAlerts(ctx)
		if err != nil {
			t.Errorf("Error fetching security alerts: %v", err)
		}
		t.Logf("Found %d security alerts", len(alerts))
	})

	// These tests need a specific PR to test against
	// Only run them if there's at least one open PR by the user
	t.Run("PR-Specific Tests", func(t *testing.T) {
		userPRs, err := github.GetUserPullRequests(ctx)
		if err != nil {
			t.Errorf("Error fetching user PRs: %v", err)
			return
		}

		if len(userPRs) == 0 {
			t.Skip("Skipping PR-specific tests: No open PRs found")
			return
		}

		testPR := userPRs[0]
		t.Logf("Testing with PR #%d in %s", testPR.Number, testPR.Repository)

		t.Run("GetPullRequestComments", func(t *testing.T) {
			comments, err := github.GetPullRequestComments(ctx, testPR.Number, testPR.Repository)
			if err != nil {
				t.Errorf("Error fetching PR comments: %v", err)
			}
			t.Logf("Found %d comments on PR #%d", len(comments), testPR.Number)
		})

		t.Run("GetPullRequestDiff", func(t *testing.T) {
			diffs, err := github.GetPullRequestDiff(ctx, testPR.Number, testPR.Repository)
			if err != nil {
				t.Errorf("Error fetching PR diff: %v", err)
			}
			t.Logf("Found diff with %d files for PR #%d", len(diffs), testPR.Number)
		})

		t.Run("GetPipelineStatus", func(t *testing.T) {
			status, err := github.GetPipelineStatus(ctx, testPR.Number, testPR.Repository)
			if err != nil {
				t.Errorf("Error fetching pipeline status: %v", err)
			}
			t.Logf("Pipeline status for PR #%d: %s", testPR.Number, status)
		})
	})
}

// TestMockGitHubIntegration tests the GitHub integration with mock data
// This test doesn't require real GitHub credentials and is useful for CI environments
func TestMockGitHubIntegration(t *testing.T) {
	// This is a simple mock test that can be expanded
	// Currently just tests the constructor and initialization validation

	github := NewGitHubIntegration("Mock GitHub")

	// Test initialization with missing required fields
	err := github.Initialize(map[string]interface{}{})
	if err == nil {
		t.Error("Expected error for missing token, got nil")
	}

	err = github.Initialize(map[string]interface{}{
		"token": "mock-token",
	})
	if err == nil {
		t.Error("Expected error for missing username, got nil")
	}

	// Successful mock initialization
	err = github.Initialize(map[string]interface{}{
		"token":    "mock-token",
		"username": "mock-user",
	})
	if err != nil {
		t.Errorf("Failed to initialize with mock data: %v", err)
	}

	// Validate type and name
	if github.GetType() != "github" {
		t.Errorf("GetType returned %s, expected 'github'", github.GetType())
	}

	if github.GetName() != "Mock GitHub" {
		t.Errorf("GetName returned %s, expected 'Mock GitHub'", github.GetName())
	}
}
