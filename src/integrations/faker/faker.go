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
	issues := make([]integrations.GenericIssue, count)
	for i := 0; i < count; i++ {
		author := integrations.GenericUser{
			ID:       faker.UUIDHyphenated(),
			Username: faker.Username(),
		}

		issues[i] = integrations.GenericIssue{
			ID:          faker.UUIDHyphenated(),
			Title:       faker.Sentence(),
			Description: faker.Paragraph(),
			Status:      randomIssueStatus(),
			Priority:    randomPriority(),
			Author:      &author,
			Labels:      []string{faker.Word(), faker.Word()},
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

		comments := []integrations.GenericComment{
			{
				ID:      faker.UUIDHyphenated(),
				Content: faker.Sentence(),
				Author: &integrations.GenericUser{
					ID:       faker.UUIDHyphenated(),
					Username: faker.Username(),
				},
				CreatedAt: time.Now().Add(-time.Duration(i*2) * time.Hour).Format(time.RFC3339),
				URL:       faker.URL(),
			},
		}

		prs[i] = integrations.GenericPullRequest{
			ID:            faker.UUIDHyphenated(),
			Title:         faker.Sentence(),
			Description:   faker.Paragraph(),
			Status:        randomPRStatus(),
			Author:        &author,
			Reviewers:     reviewers,
			Labels:        []string{faker.Word()},
			CreatedAt:     time.Now().Add(-time.Duration(i*24) * time.Hour).Format(time.RFC3339),
			UpdatedAt:     time.Now().Add(-time.Duration(i*12) * time.Hour).Format(time.RFC3339),
			URL:           faker.URL(),
			Comments:      comments,
			Source:        source,
			SourceBranch:  "feature/" + faker.Word(),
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
	items := make([]integrations.GenericWorkItem, count)
	for i := 0; i < count; i++ {
		author := integrations.GenericUser{
			ID:       faker.UUIDHyphenated(),
			Username: faker.Username(),
		}

		items[i] = integrations.GenericWorkItem{
			ID:          faker.UUIDHyphenated(),
			Type:        randomWorkItemType(),
			Title:       faker.Sentence(),
			Description: faker.Paragraph(),
			Status:      randomIssueStatus(),
			Priority:    randomPriority(),
			Author:      &author,
			Labels:      []string{faker.Word()},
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
	notifications := make([]integrations.GenericNotification, count)
	for i := 0; i < count; i++ {
		notifications[i] = integrations.GenericNotification{
			ID:        faker.UUIDHyphenated(),
			Type:      randomNotificationType(),
			Title:     faker.Sentence(),
			Content:   faker.Paragraph(),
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
	messages := make([]integrations.GenericMessage, count)
	for i := 0; i < count; i++ {
		author := integrations.GenericUser{
			ID:       faker.UUIDHyphenated(),
			Username: faker.Username(),
		}

		reactions := []integrations.Reaction{
			{
				Emoji: "👍",
				Count: i + 1,
			},
		}

		messages[i] = integrations.GenericMessage{
			ID:        faker.UUIDHyphenated(),
			Content:   faker.Sentence(),
			Author:    &author,
			CreatedAt: time.Now().Add(-time.Duration(i*2) * time.Hour).Format(time.RFC3339),
			UpdatedAt: time.Now().Add(-time.Duration(i) * time.Hour).Format(time.RFC3339),
			Channel:   "#" + faker.Word(),
			Reactions: reactions,
			Metadata: map[string]string{
				"fake": "true",
			},
		}
	}
	return messages
}

// GenerateFakeChannels generates fake channel data
func GenerateFakeChannels(count int, source string) []integrations.GenericChannel {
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

		channels[i] = integrations.GenericChannel{
			ID:          faker.UUIDHyphenated(),
			Name:        "#" + faker.Word(),
			Description: faker.Sentence(),
			IsPrivate:   i%3 == 0,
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
