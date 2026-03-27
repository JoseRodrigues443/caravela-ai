package integrations

import (
	"caravela-ai/src/integrations"
	"strconv"
	"time"
)

// ToGenericUser converts a Slack user to a generic user
func (s *SlackIntegration) ToGenericUser(user string) *integrations.GenericUser {
	return &integrations.GenericUser{
		ID:       user,
		Username: user,
		Metadata: map[string]string{
			"source": "slack",
		},
	}
}

// ToGenericMessage converts a Slack message to a generic message
func (s *SlackIntegration) ToGenericMessage(msg SlackMessage) integrations.GenericMessage {
	return integrations.GenericMessage{
		ID:        msg.ID,
		Content:   msg.Text,
		Author:    &integrations.GenericUser{ID: msg.User, Username: msg.UserName},
		CreatedAt: msg.CreatedAt.Format(time.RFC3339),
		Channel:   msg.Channel,
		ThreadID:  msg.ThreadTS,
		Source:    "slack",
		Type:      "message",
		Metadata: map[string]string{
			"source":      "slack",
			"has_mention": strconv.FormatBool(msg.HasMention),
			"is_starred":  strconv.FormatBool(msg.IsStarred),
			"is_pinned":   strconv.FormatBool(msg.IsPinned),
		},
	}
}

// ToGenericChannel converts a Slack channel to a generic channel
func (s *SlackIntegration) ToGenericChannel(channel SlackChannel) integrations.GenericChannel {
	return integrations.GenericChannel{
		ID:          channel.ID,
		Name:        channel.Name,
		Description: channel.Purpose,
	}
}

// ToGenericNotification converts a Slack notification to a generic notification
func (s *SlackIntegration) ToGenericNotification(notif SlackNotification) integrations.GenericNotification {
	return integrations.GenericNotification{
		ID:        notif.ID,
		Title:     notif.Text,
		Content:   notif.Text,
		Type:      "slack_notification",
		CreatedAt: notif.Timestamp,
		URL:       notif.Link,
	}
}
