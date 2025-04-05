package integrations

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestSlackIntegration runs tests for the Slack integration
// To run this test, you need to set the following environment variables:
// - SLACK_TOKEN: A valid Slack user token with appropriate permissions
// - SLACK_BOT_TOKEN: A valid Slack bot token (optional)
// - SLACK_USER_ID: Your Slack user ID
// - SLACK_CHANNEL: A channel ID to test with
func TestSlackIntegration(t *testing.T) {
	// Skip test if running in CI without credentials
	token := os.Getenv("SLACK_TOKEN")
	userID := os.Getenv("SLACK_USER_ID")
	testChannel := os.Getenv("SLACK_CHANNEL")
	botToken := os.Getenv("SLACK_BOT_TOKEN")

	if token == "" || userID == "" {
		t.Skip("Skipping Slack integration test: SLACK_TOKEN or SLACK_USER_ID not set")
	}

	// Create a new Slack integration
	slack := NewSlackIntegration("Slack Test")

	// Test initialization
	t.Run("Initialize", func(t *testing.T) {
		config := map[string]interface{}{
			"token":     token,
			"user_id":   userID,
			"channels":  []string{testChannel},
			"bot_token": botToken,
		}

		err := slack.Initialize(config)
		if err != nil {
			t.Fatalf("Failed to initialize Slack integration: %v", err)
		}

		// Verify initialization
		if slack.Token != token {
			t.Errorf("Token not set correctly")
		}

		if slack.UserID != userID {
			t.Errorf("UserID not set correctly")
		}

		if len(slack.Channels) != 1 || slack.Channels[0] != testChannel {
			t.Errorf("Channels not set correctly")
		}

		if slack.BotToken != botToken {
			t.Errorf("BotToken not set correctly")
		}
	})

	// Test validation
	t.Run("Validate", func(t *testing.T) {
		err := slack.Validate()
		if err != nil {
			t.Errorf("Validation failed: %v", err)
		}

		// Test with invalid config
		invalidSlack := NewSlackIntegration("Invalid")
		if err := invalidSlack.Validate(); err == nil {
			t.Errorf("Expected validation to fail for uninitialized integration")
		}
	})

	// Test GetType and GetName
	t.Run("GetType", func(t *testing.T) {
		if slack.GetType() != "slack" {
			t.Errorf("GetType returned %s, expected 'slack'", slack.GetType())
		}
	})

	t.Run("GetName", func(t *testing.T) {
		if slack.GetName() != "Slack Test" {
			t.Errorf("GetName returned %s, expected 'Slack Test'", slack.GetName())
		}
	})

	// Create a context with timeout for API calls
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Skip the following tests if no test channel is provided
	if testChannel == "" {
		t.Skip("Skipping channel-specific tests: SLACK_CHANNEL not set")
	}

	// Test API methods (these may fail if the user doesn't have the right permissions)
	t.Run("GetUserChannels", func(t *testing.T) {
		channels, err := slack.GetUserChannels(ctx)
		if err != nil {
			t.Errorf("Error fetching user channels: %v", err)
		}
		t.Logf("Found %d channels", len(channels))
	})

	t.Run("GetChannelMessages", func(t *testing.T) {
		// Use a 24-hour window
		since := time.Now().Add(-24 * time.Hour)
		messages, err := slack.GetChannelMessages(ctx, testChannel, since)
		if err != nil {
			t.Errorf("Error fetching channel messages: %v", err)
		}
		t.Logf("Found %d messages in the channel", len(messages))
	})

	t.Run("GetNotifications", func(t *testing.T) {
		notifications, err := slack.GetNotifications(ctx)
		if err != nil {
			t.Errorf("Error fetching notifications: %v", err)
		}
		t.Logf("Found %d notifications", len(notifications))
	})

	t.Run("GetUnreadMessages", func(t *testing.T) {
		messages, err := slack.GetUnreadMessages(ctx)
		if err != nil {
			t.Errorf("Error fetching unread messages: %v", err)
		}
		t.Logf("Found %d unread messages", len(messages))
	})

	t.Run("GetMentions", func(t *testing.T) {
		mentions, err := slack.GetMentions(ctx)
		if err != nil {
			t.Errorf("Error fetching mentions: %v", err)
		}
		t.Logf("Found %d mentions", len(mentions))
	})

	// These tests require a message to exist in the channel
	t.Run("Message-Specific Tests", func(t *testing.T) {
		// First, get recent messages from the test channel
		since := time.Now().Add(-24 * time.Hour)
		messages, err := slack.GetChannelMessages(ctx, testChannel, since)
		if err != nil {
			t.Errorf("Error fetching channel messages: %v", err)
			return
		}

		if len(messages) == 0 {
			t.Skip("Skipping message-specific tests: No messages found in test channel")
			return
		}

		testMessage := messages[0]
		t.Logf("Testing with message: %s", testMessage.ID)

		// Test GetContextInChat with the test message
		t.Run("GetContextInChat", func(t *testing.T) {
			contextMessages, err := slack.GetContextInChat(ctx, testChannel, testMessage.Timestamp, 5)
			if err != nil {
				t.Errorf("Error fetching message context: %v", err)
			}
			t.Logf("Found %d messages in context", len(contextMessages))
		})

		// Test thread-related functions if the test message is part of a thread
		if testMessage.ThreadTS != "" {
			t.Run("GetThreadMessages", func(t *testing.T) {
				thread, err := slack.GetThreadMessages(ctx, testChannel, testMessage.ThreadTS)
				if err != nil {
					t.Errorf("Error fetching thread messages: %v", err)
				} else {
					t.Logf("Found thread with %d replies", thread.ReplyCount)
				}
			})
		}
	})

	// Test user-related functions
	t.Run("GetUserInfo", func(t *testing.T) {
		userInfo, err := slack.GetUserInfo(ctx, userID)
		if err != nil {
			t.Errorf("Error fetching user info: %v", err)
		} else {
			t.Logf("Got info for user: %s", userInfo.Name)
		}
	})

	t.Run("GetWorkspaceUsers", func(t *testing.T) {
		users, err := slack.GetWorkspaceUsers(ctx)
		if err != nil {
			t.Errorf("Error fetching workspace users: %v", err)
		}
		t.Logf("Found %d users in the workspace", len(users))
	})

	// Test channel operations if both tokens are available
	if botToken != "" {
		t.Run("SendMessage", func(t *testing.T) {
			timestamp, err := slack.SendMessage(ctx, testChannel, "This is a test message from the integration test")
			if err != nil {
				t.Errorf("Error sending message: %v", err)
			} else {
				t.Logf("Message sent with timestamp: %s", timestamp)

				// Test reaction to the sent message
				t.Run("AddReaction", func(t *testing.T) {
					err := slack.AddReaction(ctx, testChannel, timestamp, "thumbsup")
					if err != nil {
						t.Errorf("Error adding reaction: %v", err)
					}
				})

				// Test marking the message as read
				t.Run("MarkMessageRead", func(t *testing.T) {
					err := slack.MarkMessageRead(ctx, testChannel, timestamp)
					if err != nil {
						t.Errorf("Error marking message as read: %v", err)
					}
				})
			}
		})
	}

	// Test search functionality
	t.Run("SearchMessages", func(t *testing.T) {
		// Search for messages containing "hello"
		messages, err := slack.SearchMessages(ctx, "hello")
		if err != nil {
			t.Errorf("Error searching messages: %v", err)
		}
		t.Logf("Found %d messages matching search", len(messages))
	})

	// Test starred items
	t.Run("GetStarredItems", func(t *testing.T) {
		items, err := slack.GetStarredItems(ctx)
		if err != nil {
			t.Errorf("Error fetching starred items: %v", err)
		}
		t.Logf("Found %d starred items", len(items))
	})

	// Test channel listing
	t.Run("GetWorkspaceChannels", func(t *testing.T) {
		channels, err := slack.GetWorkspaceChannels(ctx)
		if err != nil {
			t.Errorf("Error fetching workspace channels: %v", err)
		}
		t.Logf("Found %d channels in the workspace", len(channels))
	})
}

// TestMockSlackIntegration tests the Slack integration with mock data
// This test doesn't require real Slack credentials and is useful for CI environments
func TestMockSlackIntegration(t *testing.T) {
	// Create a new Slack integration
	slack := NewSlackIntegration("Mock Slack")

	// Test initialization with missing required fields
	err := slack.Initialize(map[string]interface{}{})
	if err == nil {
		t.Error("Expected error for missing token, got nil")
	}

	err = slack.Initialize(map[string]interface{}{
		"token": "mock-token",
	})
	if err == nil {
		t.Error("Expected error for missing user_id, got nil")
	}

	// Successful mock initialization
	err = slack.Initialize(map[string]interface{}{
		"token":   "mock-token",
		"user_id": "mock-user-id",
	})
	if err != nil {
		t.Errorf("Failed to initialize with mock data: %v", err)
	}

	// Validate type and name
	if slack.GetType() != "slack" {
		t.Errorf("GetType returned %s, expected 'slack'", slack.GetType())
	}

	if slack.GetName() != "Mock Slack" {
		t.Errorf("GetName returned %s, expected 'Mock Slack'", slack.GetName())
	}

	// Test validation
	err = slack.Validate()
	if err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	// Test mockable functions that don't require actual API calls
	if !slack.messageMentionsUser("Hello <@mock-user-id> how are you?") {
		t.Error("messageMentionsUser failed to detect mention")
	}

	if slack.messageMentionsUser("Hello there, no mention here") {
		t.Error("messageMentionsUser incorrectly detected mention")
	}

	// Test timestamp parsing
	ts := "1609459200.000001"
	parsedTime, err := parseTimestamp(ts)
	if err != nil {
		t.Errorf("Failed to parse timestamp: %v", err)
	}

	expectedTime := time.Date(2021, 1, 1, 0, 0, 0, 1000, time.UTC)
	if !parsedTime.Equal(expectedTime) {
		t.Errorf("Timestamp parsed incorrectly. Got %v, expected %v", parsedTime, expectedTime)
	}
}
