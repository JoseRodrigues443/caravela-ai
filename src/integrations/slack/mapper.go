package integrations

import (
	"time"
)

// ToGenericUser converts a Slack user to a generic user
func (s *SlackIntegration) ToGenericUser(user SlackUser) *GenericUser {
	return &GenericUser{
		ID:          user.ID,
		Username:    user.Name,
		DisplayName: user.RealName,
		Email:       user.Email,
		AvatarURL:   user.Avatar,
		Status:      user.Status,
		Metadata: map[string]string{
			"source":   "slack",
			"presence": user.Presence,
			"is_bot":   string(user.IsBot),
		},
	}
}

// ToGenericMessage converts a Slack message to a generic message
func (s *SlackIntegration) ToGenericMessage(msg SlackMessage) GenericMessage {
	attachments := make([]Attachment, 0, len(msg.Attachments))
	for _, att := range msg.Attachments {
		attachments = append(attachments, Attachment{
			ID:    att.ID,
			Title: att.Title,
			URL:   att.FileURL,
			Type:  "file",
		})
	}

	reactions := make([]Reaction, 0, len(msg.Reactions))
	for _, react := range msg.Reactions {
		reactions = append(reactions, Reaction{
			Emoji:   react.Name,
			Count:   react.Count,
			UserIDs: react.Users,
		})
	}

	return GenericMessage{
		ID:          msg.ID,
		Content:     msg.Text,
		Author:      &GenericUser{ID: msg.User, Username: msg.UserName},
		CreatedAt:   msg.CreatedAt.Format(time.RFC3339),
		Channel:     msg.Channel,
		ThreadID:    msg.ThreadTS,
		Attachments: attachments,
		Reactions:   reactions,
		Metadata: map[string]string{
			"source":       "slack",
			"channel_name": msg.ChannelName,
			"is_starred":   string(msg.IsStarred),
			"is_pinned":    string(msg.IsPinned),
		},
	}
}

// ToGenericChannel converts a Slack channel to a generic channel
func (s *SlackIntegration) ToGenericChannel(ch SlackChannel) GenericChannel {
	members := make([]*GenericUser, 0)
	// Note: We would need to fetch actual user details to populate this properly
	
	return GenericChannel{
		ID:          ch.ID,
		Name:        ch.Name,
		Description: ch.Purpose,
		IsPrivate:   ch.IsPrivate,
		Members:     members,
		CreatedAt:   ch.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   ch.LastActivity.Format(time.RFC3339),
		Source:      "slack",
		Metadata: map[string]string{
			"topic":        ch.Topic,
			"member_count": string(ch.MemberCount),
			"unread_count": string(ch.UnreadCount),
		},
	}
}

// ToGenericNotification converts a Slack notification to a generic notification
func (s *SlackIntegration) ToGenericNotification(notif SlackNotification) GenericNotification {
	return GenericNotification{
		ID:        notif.ID,
		Type:      notif.Type,
		Title:     notif.Type,
		Content:   notif.Text,
		CreatedAt: notif.CreatedAt.Format(time.RFC3339),
		URL:       notif.Link,
		IsRead:    false,
		Source:    "slack",
		Metadata: map[string]string{
			"channel":   notif.Channel,
			"timestamp": notif.Timestamp,
			"user":      notif.User,
		},
	}
} 