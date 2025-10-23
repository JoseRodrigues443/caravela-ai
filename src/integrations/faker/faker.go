package faker

import (
	"caravela-ai/src/integrations"
	"fmt"
	"time"

	"github.com/go-faker/faker/v4"
)

// GenerateFakeUsers generates fake user data
func GenerateFakeUsers(count int) []integrations.GenericUser {
	users := make([]integrations.GenericUser, count)
	for i := 0; i < count; i++ {
		users[i] = integrations.GenericUser{
			ID:          faker.UUIDHyphenated(),
			Username:    faker.Username(),
			Email:       faker.Email(),
			DisplayName: faker.Name(),
			AvatarURL:   faker.URL(),
			Status:      randomStatus(),
			Metadata: map[string]string{
				"fake": "true",
			},
		}
	}
	return users
}

// GenerateFakeIssues generates fake issue data
func GenerateFakeIssues(count int, source string) []integrations.GenericIssue {
	issueTemplates := []struct {
		title       string
		description string
		labels      []string
	}{
		{
			title:       "Fix authentication timeout in login flow",
			description: "Users are experiencing 30-second timeouts when logging in. Need to investigate the session management and increase timeout values.",
			labels:      []string{"bug", "authentication"},
		},
		{
			title:       "Add dark mode support to dashboard",
			description: "Implement a dark theme toggle in the user settings. Should include proper color schemes and persist user preference.",
			labels:      []string{"enhancement", "ui"},
		},
		{
			title:       "Optimize database queries for large datasets",
			description: "Performance issue with queries taking >5 seconds on tables with 100k+ records. Need to add proper indexing and query optimization.",
			labels:      []string{"performance", "database"},
		},
		{
			title:       "Implement user role-based permissions",
			description: "Add support for different user roles (admin, editor, viewer) with appropriate access controls throughout the application.",
			labels:      []string{"feature", "security"},
		},
		{
			title:       "Fix memory leak in background tasks",
			description: "Background workers are consuming increasing memory over time. Need to investigate and fix the memory management issue.",
			labels:      []string{"bug", "performance"},
		},
		{
			title:       "Add API rate limiting",
			description: "Implement rate limiting to prevent API abuse. Should support different limits for different endpoints and user types.",
			labels:      []string{"feature", "security"},
		},
		{
			title:       "Update dependencies to latest versions",
			description: "Security audit revealed several outdated dependencies with known vulnerabilities. Need to update and test compatibility.",
			labels:      []string{"maintenance", "security"},
		},
		{
			title:       "Improve error handling in file upload",
			description: "File upload errors are not being handled gracefully. Users see generic error messages instead of helpful feedback.",
			labels:      []string{"bug", "ux"},
		},
		{
			title:       "Add comprehensive logging system",
			description: "Implement structured logging with different levels (debug, info, warn, error) and proper log aggregation.",
			labels:      []string{"feature", "monitoring"},
		},
		{
			title:       "Create automated test suite",
			description: "Set up unit tests, integration tests, and end-to-end tests to improve code quality and catch regressions early.",
			labels:      []string{"testing", "quality"},
		},
	}

	issues := make([]integrations.GenericIssue, count)
	for i := 0; i < count; i++ {
		author := integrations.GenericUser{
			ID:       faker.UUIDHyphenated(),
			Username: faker.Username(),
		}

		template := issueTemplates[i%len(issueTemplates)]
		issues[i] = integrations.GenericIssue{
			ID:          faker.UUIDHyphenated(),
			Title:       template.title,
			Description: template.description,
			Status:      randomIssueStatus(),
			Priority:    randomPriority(),
			Author:      &author,
			Labels:      template.labels,
			CreatedAt:   time.Now().Add(-time.Duration(i*24) * time.Hour).Format(time.RFC3339),
			UpdatedAt:   time.Now().Add(-time.Duration(i*12) * time.Hour).Format(time.RFC3339),
			URL:         faker.URL(),
			Source:      source,
			Metadata: map[string]string{
				"fake":   "true",
				"number": fmt.Sprintf("%d", i+1),
			},
		}
	}
	return issues
}

// GenerateFakePullRequests generates fake pull request data
func GenerateFakePullRequests(count int, source string) []integrations.GenericPullRequest {
	prTemplates := []struct {
		title       string
		description string
		branch      string
		labels      []string
		comments    []string
	}{
		{
			title:       "feat: Add user authentication with JWT tokens",
			description: "Implements secure user authentication using JWT tokens with refresh token support. Includes login, logout, and token validation endpoints.",
			branch:      "feature/jwt-auth",
			labels:      []string{"feature", "security"},
			comments:    []string{"Looks good! Just need to add rate limiting for login attempts.", "Consider adding 2FA support in a follow-up PR."},
		},
		{
			title:       "fix: Resolve memory leak in background job processor",
			description: "Fixes memory leak caused by improper cleanup of goroutines in the background job processor. Memory usage now remains stable over time.",
			branch:      "fix/memory-leak",
			labels:      []string{"bug", "performance"},
			comments:    []string{"Great catch! This was causing issues in production.", "Tested locally and memory usage looks much better now."},
		},
		{
			title:       "refactor: Improve database connection pooling",
			description: "Refactors database connection management to use proper connection pooling and reduces connection overhead by 40%.",
			branch:      "refactor/db-pooling",
			labels:      []string{"refactor", "database"},
			comments:    []string{"Performance improvement looks significant. Good work!", "Should we add connection health checks?"},
		},
		{
			title:       "docs: Update API documentation with examples",
			description: "Adds comprehensive examples to API documentation and improves endpoint descriptions for better developer experience.",
			branch:      "docs/api-examples",
			labels:      []string{"documentation"},
			comments:    []string{"Much clearer now! The examples really help.", "Consider adding Postman collection as well."},
		},
		{
			title:       "test: Add integration tests for user management",
			description: "Adds comprehensive integration tests covering user registration, login, profile updates, and account deletion scenarios.",
			branch:      "test/user-integration",
			labels:      []string{"testing"},
			comments:    []string{"Excellent test coverage! This will help catch regressions.", "Edge cases are well covered."},
		},
		{
			title:       "feat: Implement real-time notifications",
			description: "Adds WebSocket support for real-time notifications. Users will receive instant updates for mentions, comments, and system alerts.",
			branch:      "feature/realtime-notifications",
			labels:      []string{"feature", "websocket"},
			comments:    []string{"This is going to be a game-changer for user engagement!", "Make sure to handle connection drops gracefully."},
		},
		{
			title:       "fix: Handle edge case in file upload validation",
			description: "Fixes validation logic that was incorrectly rejecting valid file types. Now properly validates MIME types and file extensions.",
			branch:      "fix/file-validation",
			labels:      []string{"bug", "validation"},
			comments:    []string{"This was causing issues for users uploading images.", "Good to see proper MIME type checking."},
		},
		{
			title:       "perf: Optimize search queries with proper indexing",
			description: "Adds database indexes for frequently searched fields and optimizes query patterns. Search performance improved by 60%.",
			branch:      "perf/search-optimization",
			labels:      []string{"performance", "database"},
			comments:    []string{"Search is much faster now! Great optimization.", "Should we add full-text search support?"},
		},
		{
			title:       "feat: Add bulk operations for user management",
			description: "Implements bulk user operations (import, export, delete) with progress tracking and error handling for admin users.",
			branch:      "feature/bulk-operations",
			labels:      []string{"feature", "admin"},
			comments:    []string{"This will save admins a lot of time!", "Progress tracking is a nice touch."},
		},
		{
			title:       "chore: Update dependencies and fix security vulnerabilities",
			description: "Updates all dependencies to latest versions and patches security vulnerabilities identified in dependency audit.",
			branch:      "chore/dependency-update",
			labels:      []string{"maintenance", "security"},
			comments:    []string{"Security updates are always important. Thanks!", "All tests passing after the updates."},
		},
	}

	prs := make([]integrations.GenericPullRequest, count)
	for i := 0; i < count; i++ {
		author := integrations.GenericUser{
			ID:       faker.UUIDHyphenated(),
			Username: faker.Username(),
		}

		reviewers := []*integrations.GenericUser{
			{
				ID:       faker.UUIDHyphenated(),
				Username: faker.Username(),
			},
			{
				ID:       faker.UUIDHyphenated(),
				Username: faker.Username(),
			},
		}

		template := prTemplates[i%len(prTemplates)]
		var comments []integrations.GenericComment
		for j, commentText := range template.comments {
			comments = append(comments, integrations.GenericComment{
				ID:      faker.UUIDHyphenated(),
				Content: commentText,
				Author: &integrations.GenericUser{
					ID:       faker.UUIDHyphenated(),
					Username: faker.Username(),
				},
				CreatedAt: time.Now().Add(-time.Duration(i*2+j) * time.Hour).Format(time.RFC3339),
				URL:       faker.URL(),
			})
		}

		prs[i] = integrations.GenericPullRequest{
			ID:            faker.UUIDHyphenated(),
			Title:         template.title,
			Description:   template.description,
			Status:        randomPRStatus(),
			Author:        &author,
			Reviewers:     reviewers,
			Labels:        template.labels,
			CreatedAt:     time.Now().Add(-time.Duration(i*24) * time.Hour).Format(time.RFC3339),
			UpdatedAt:     time.Now().Add(-time.Duration(i*12) * time.Hour).Format(time.RFC3339),
			URL:           faker.URL(),
			Comments:      comments,
			Source:        source,
			SourceBranch:  template.branch,
			TargetBranch:  "main",
			MergeStatus:   randomMergeStatus(),
			PipelineState: randomPipelineStatus(),
			Metadata: map[string]string{
				"fake":   "true",
				"number": fmt.Sprintf("%d", i+1),
			},
		}
	}
	return prs
}

// GenerateFakeWorkItems generates fake work item data
func GenerateFakeWorkItems(count int, source string) []integrations.GenericWorkItem {
	workItemTemplates := []struct {
		title       string
		description string
		itemType    string
		labels      []string
	}{
		{
			title:       "Implement user authentication system",
			description: "As a developer, I want to implement a secure authentication system so that users can safely access the application. This includes JWT tokens, password hashing, and session management.",
			itemType:    "story",
			labels:      []string{"authentication", "security"},
		},
		{
			title:       "Fix database connection timeout issue",
			description: "Database connections are timing out after 30 seconds, causing application errors. Need to investigate connection pooling and timeout configurations.",
			itemType:    "bug",
			labels:      []string{"database", "performance"},
		},
		{
			title:       "Add comprehensive API documentation",
			description: "Create detailed API documentation with examples, error codes, and authentication requirements to improve developer experience.",
			itemType:    "task",
			labels:      []string{"documentation", "api"},
		},
		{
			title:       "Optimize application performance",
			description: "Epic: Improve overall application performance by 50% through code optimization, caching strategies, and database query improvements.",
			itemType:    "epic",
			labels:      []string{"performance", "optimization"},
		},
		{
			title:       "Implement real-time notifications",
			description: "Add WebSocket support for real-time notifications to keep users informed of important events and updates.",
			itemType:    "story",
			labels:      []string{"websocket", "notifications"},
		},
		{
			title:       "Fix memory leak in background processes",
			description: "Background job processor is consuming increasing memory over time, eventually causing system instability.",
			itemType:    "bug",
			labels:      []string{"memory", "background-jobs"},
		},
		{
			title:       "Add automated testing pipeline",
			description: "Set up CI/CD pipeline with automated testing, code quality checks, and deployment automation.",
			itemType:    "task",
			labels:      []string{"testing", "ci-cd"},
		},
		{
			title:       "Enhance user interface design",
			description: "Improve the overall user experience with better UI components, responsive design, and accessibility features.",
			itemType:    "story",
			labels:      []string{"ui", "ux", "accessibility"},
		},
		{
			title:       "Implement role-based access control",
			description: "Add support for different user roles (admin, editor, viewer) with appropriate permissions and access controls.",
			itemType:    "story",
			labels:      []string{"security", "permissions"},
		},
		{
			title:       "Add monitoring and alerting system",
			description: "Implement comprehensive monitoring with metrics, logs, and alerts to ensure system reliability and performance.",
			itemType:    "task",
			labels:      []string{"monitoring", "alerting"},
		},
	}

	items := make([]integrations.GenericWorkItem, count)
	for i := 0; i < count; i++ {
		author := integrations.GenericUser{
			ID:       faker.UUIDHyphenated(),
			Username: faker.Username(),
		}

		template := workItemTemplates[i%len(workItemTemplates)]
		items[i] = integrations.GenericWorkItem{
			ID:          faker.UUIDHyphenated(),
			Type:        template.itemType,
			Title:       template.title,
			Description: template.description,
			Status:      randomIssueStatus(),
			Priority:    randomPriority(),
			Author:      &author,
			Labels:      template.labels,
			CreatedAt:   time.Now().Add(-time.Duration(i*24) * time.Hour).Format(time.RFC3339),
			UpdatedAt:   time.Now().Add(-time.Duration(i*12) * time.Hour).Format(time.RFC3339),
			URL:         faker.URL(),
			Source:      source,
			Metadata: map[string]string{
				"fake": "true",
			},
		}
	}
	return items
}

// GenerateFakeNotifications generates fake notification data
func GenerateFakeNotifications(count int, source string) []integrations.GenericNotification {
	notificationTemplates := []struct {
		title     string
		content   string
		notifType string
	}{
		{
			title:     "New pull request review requested",
			content:   "You've been requested to review PR #42: 'feat: Add user authentication with JWT tokens'",
			notifType: "review_request",
		},
		{
			title:     "Issue assigned to you",
			content:   "Issue #15 'Fix authentication timeout in login flow' has been assigned to you",
			notifType: "mention",
		},
		{
			title:     "Security alert: Dependency vulnerability",
			content:   "High severity vulnerability detected in package 'lodash' version 4.17.15. Update recommended.",
			notifType: "security_alert",
		},
		{
			title:     "Build pipeline failed",
			content:   "Build for branch 'feature/jwt-auth' failed due to test failures. Check the logs for details.",
			notifType: "comment",
		},
		{
			title:     "Pull request merged",
			content:   "PR #38 'fix: Resolve memory leak in background job processor' has been merged into main",
			notifType: "comment",
		},
		{
			title:     "New comment on your issue",
			content:   "Sarah Johnson commented on issue #12: 'This looks like a race condition in the database connection pool'",
			notifType: "comment",
		},
		{
			title:     "Deployment successful",
			content:   "Version 2.1.3 has been successfully deployed to production environment",
			notifType: "mention",
		},
		{
			title:     "Code review completed",
			content:   "Your PR #41 'refactor: Improve database connection pooling' has been approved by Alex Chen",
			notifType: "review_request",
		},
		{
			title:     "Team mention in Slack",
			content:   "You were mentioned in #dev-team: 'Can someone help with the API rate limiting implementation?'",
			notifType: "mention",
		},
		{
			title:     "Scheduled maintenance reminder",
			content:   "Scheduled maintenance window starting in 2 hours. System will be unavailable for 30 minutes.",
			notifType: "security_alert",
		},
		{
			title:     "New team member joined",
			content:   "Welcome Mike Rodriguez to the development team! They've been added to all relevant repositories.",
			notifType: "mention",
		},
		{
			title:     "Performance alert",
			content:   "API response times are 3x slower than usual. Investigation recommended.",
			notifType: "security_alert",
		},
	}

	notifications := make([]integrations.GenericNotification, count)
	for i := 0; i < count; i++ {
		template := notificationTemplates[i%len(notificationTemplates)]
		notifications[i] = integrations.GenericNotification{
			ID:        faker.UUIDHyphenated(),
			Type:      template.notifType,
			Title:     template.title,
			Content:   template.content,
			CreatedAt: time.Now().Add(-time.Duration(i*6) * time.Hour).Format(time.RFC3339),
			URL:       faker.URL(),
			IsRead:    i%2 == 0,
			Source:    source,
			Metadata: map[string]string{
				"fake": "true",
			},
		}
	}
	return notifications
}

// GenerateFakeMessages generates fake message data
func GenerateFakeMessages(count int, source string) []integrations.GenericMessage {
	messageTemplates := []struct {
		content   string
		channel   string
		reactions []integrations.Reaction
	}{
		{
			content: "Hey team! The new authentication system is ready for testing. Can someone review the PR?",
			channel: "#dev-team",
			reactions: []integrations.Reaction{
				{Emoji: "👍", Count: 3},
				{Emoji: "🚀", Count: 2},
			},
		},
		{
			content: "Just deployed v2.1.3 to production. All systems green! 🎉",
			channel: "#deployments",
			reactions: []integrations.Reaction{
				{Emoji: "🎉", Count: 5},
				{Emoji: "✅", Count: 4},
			},
		},
		{
			content: "Anyone else experiencing slow API response times? Getting 3-4 second delays",
			channel: "#dev-team",
			reactions: []integrations.Reaction{
				{Emoji: "😰", Count: 2},
			},
		},
		{
			content: "Great work on the database optimization! Performance improved by 60% 📈",
			channel: "#performance",
			reactions: []integrations.Reaction{
				{Emoji: "🔥", Count: 6},
				{Emoji: "👏", Count: 4},
			},
		},
		{
			content: "Reminder: Code review meeting at 2 PM today. Please have your PRs ready",
			channel: "#general",
			reactions: []integrations.Reaction{
				{Emoji: "👀", Count: 8},
			},
		},
		{
			content: "Found a memory leak in the background job processor. Working on a fix now",
			channel: "#bugs",
			reactions: []integrations.Reaction{
				{Emoji: "🐛", Count: 1},
				{Emoji: "🔧", Count: 2},
			},
		},
		{
			content: "New team member Mike Rodriguez joined today! Welcome aboard! 🎊",
			channel: "#general",
			reactions: []integrations.Reaction{
				{Emoji: "🎊", Count: 12},
				{Emoji: "👋", Count: 8},
			},
		},
		{
			content: "Security audit completed. Found 3 vulnerabilities that need immediate attention",
			channel: "#security",
			reactions: []integrations.Reaction{
				{Emoji: "⚠️", Count: 4},
			},
		},
		{
			content: "The new dark mode looks amazing! Great work on the UI improvements",
			channel: "#design",
			reactions: []integrations.Reaction{
				{Emoji: "✨", Count: 7},
				{Emoji: "🌙", Count: 3},
			},
		},
		{
			content: "Scheduled maintenance tonight from 11 PM to 12 AM. System will be unavailable",
			channel: "#announcements",
			reactions: []integrations.Reaction{
				{Emoji: "📢", Count: 1},
			},
		},
	}

	messages := make([]integrations.GenericMessage, count)
	for i := 0; i < count; i++ {
		author := integrations.GenericUser{
			ID:       faker.UUIDHyphenated(),
			Username: faker.Username(),
		}

		template := messageTemplates[i%len(messageTemplates)]
		messages[i] = integrations.GenericMessage{
			ID:        faker.UUIDHyphenated(),
			Content:   template.content,
			Author:    &author,
			CreatedAt: time.Now().Add(-time.Duration(i*2) * time.Hour).Format(time.RFC3339),
			UpdatedAt: time.Now().Add(-time.Duration(i) * time.Hour).Format(time.RFC3339),
			Channel:   template.channel,
			Reactions: template.reactions,
			Metadata: map[string]string{
				"fake": "true",
			},
		}
	}
	return messages
}

// GenerateFakeChannels generates fake channel data
func GenerateFakeChannels(count int, source string) []integrations.GenericChannel {
	channelTemplates := []struct {
		name        string
		description string
		isPrivate   bool
	}{
		{
			name:        "#general",
			description: "General team discussions and announcements",
			isPrivate:   false,
		},
		{
			name:        "#dev-team",
			description: "Development team discussions and code reviews",
			isPrivate:   false,
		},
		{
			name:        "#deployments",
			description: "Deployment notifications and status updates",
			isPrivate:   false,
		},
		{
			name:        "#security",
			description: "Security alerts and vulnerability discussions",
			isPrivate:   true,
		},
		{
			name:        "#performance",
			description: "Performance monitoring and optimization discussions",
			isPrivate:   false,
		},
		{
			name:        "#bugs",
			description: "Bug reports and issue tracking",
			isPrivate:   false,
		},
		{
			name:        "#design",
			description: "UI/UX design discussions and feedback",
			isPrivate:   false,
		},
		{
			name:        "#announcements",
			description: "Important announcements and company updates",
			isPrivate:   false,
		},
	}

	channels := make([]integrations.GenericChannel, count)
	for i := 0; i < count; i++ {
		members := []*integrations.GenericUser{
			{
				ID:       faker.UUIDHyphenated(),
				Username: faker.Username(),
			},
			{
				ID:       faker.UUIDHyphenated(),
				Username: faker.Username(),
			},
		}

		template := channelTemplates[i%len(channelTemplates)]
		channels[i] = integrations.GenericChannel{
			ID:          faker.UUIDHyphenated(),
			Name:        template.name,
			Description: template.description,
			IsPrivate:   template.isPrivate,
			Members:     members,
			CreatedAt:   time.Now().Add(-time.Duration(i*72) * time.Hour).Format(time.RFC3339),
			Source:      source,
			Metadata: map[string]string{
				"fake": "true",
			},
		}
	}
	return channels
}

// Helper functions for random values
func randomStatus() string {
	statuses := []string{"active", "away", "busy", "offline"}
	return statuses[time.Now().UnixNano()%int64(len(statuses))]
}

func randomIssueStatus() string {
	statuses := []string{"open", "in_progress", "review", "closed"}
	return statuses[time.Now().UnixNano()%int64(len(statuses))]
}

func randomPriority() string {
	priorities := []string{"low", "medium", "high", "critical"}
	return priorities[time.Now().UnixNano()%int64(len(priorities))]
}

func randomPRStatus() string {
	statuses := []string{"open", "approved", "changes_requested", "merged"}
	return statuses[time.Now().UnixNano()%int64(len(statuses))]
}

func randomMergeStatus() string {
	statuses := []string{"mergeable", "conflicting", "unknown"}
	return statuses[time.Now().UnixNano()%int64(len(statuses))]
}

func randomPipelineStatus() string {
	statuses := []string{"SUCCESS", "FAILURE", "PENDING", "RUNNING"}
	return statuses[time.Now().UnixNano()%int64(len(statuses))]
}

func randomWorkItemType() string {
	types := []string{"task", "story", "epic", "bug"}
	return types[time.Now().UnixNano()%int64(len(types))]
}

func randomNotificationType() string {
	types := []string{"mention", "comment", "review_request", "security_alert"}
	return types[time.Now().UnixNano()%int64(len(types))]
}
