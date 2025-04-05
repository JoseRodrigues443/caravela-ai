package integrations

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/slack-go/slack"
)

// SlackIntegration implements the Integration interface for Slack
type SlackIntegration struct {
	Name        string
	Token       string
	BotToken    string
	UserID      string
	Workspaces  []string
	Channels    []string
	client      *slack.Client
	botClient   *slack.Client
	initialized bool
}

// SlackMessage represents a Slack message
type SlackMessage struct {
	ID          string            `json:"id"`
	Text        string            `json:"text"`
	Channel     string            `json:"channel"`
	ChannelName string            `json:"channelName"`
	Timestamp   string            `json:"timestamp"`
	CreatedAt   time.Time         `json:"createdAt"`
	User        string            `json:"user"`
	UserName    string            `json:"userName"`
	ThreadTS    string            `json:"threadTs,omitempty"`
	HasMention  bool              `json:"hasMention"`
	Attachments []SlackAttachment `json:"attachments,omitempty"`
	Reactions   []SlackReaction   `json:"reactions,omitempty"`
	IsStarred   bool              `json:"isStarred"`
	IsPinned    bool              `json:"isPinned"`
}

// SlackAttachment represents a message attachment
type SlackAttachment struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Text     string `json:"text"`
	ImageURL string `json:"imageUrl,omitempty"`
	FileURL  string `json:"fileUrl,omitempty"`
}

// SlackReaction represents a reaction to a message
type SlackReaction struct {
	Name  string   `json:"name"`
	Count int      `json:"count"`
	Users []string `json:"users"`
}

// SlackThread represents a thread of messages
type SlackThread struct {
	ParentMessage SlackMessage   `json:"parentMessage"`
	Replies       []SlackMessage `json:"replies"`
	ReplyCount    int            `json:"replyCount"`
	UnreadCount   int            `json:"unreadCount"`
}

// SlackChannel represents a Slack channel
type SlackChannel struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	IsPrivate    bool      `json:"isPrivate"`
	IsMember     bool      `json:"isMember"`
	Topic        string    `json:"topic"`
	Purpose      string    `json:"purpose"`
	MemberCount  int       `json:"memberCount"`
	CreatedAt    time.Time `json:"createdAt"`
	LastActivity time.Time `json:"lastActivity"`
	UnreadCount  int       `json:"unreadCount"`
}

// SlackUser represents a Slack user
type SlackUser struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	RealName string `json:"realName"`
	Email    string `json:"email,omitempty"`
	Avatar   string `json:"avatar"`
	Status   string `json:"status"`
	Presence string `json:"presence"`
	IsBot    bool   `json:"isBot"`
}

// SlackNotification represents a notification from Slack
type SlackNotification struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"` // message, mention, reaction, channel_join, etc.
	Channel   string    `json:"channel"`
	Timestamp string    `json:"timestamp"`
	CreatedAt time.Time `json:"createdAt"`
	User      string    `json:"user"`
	Text      string    `json:"text"`
	Link      string    `json:"link"`
}

// GetName returns the name of the Slack integration
func (s *SlackIntegration) GetName() string {
	return s.Name
}

// Initialize sets up the Slack integration with the necessary configuration
func (s *SlackIntegration) Initialize(config map[string]interface{}) error {
	if token, ok := config["token"].(string); ok {
		s.Token = token
	} else {
		return errors.New("slack token is required")
	}

	if botToken, ok := config["bot_token"].(string); ok {
		s.BotToken = botToken
	}

	if userID, ok := config["user_id"].(string); ok {
		s.UserID = userID
	} else {
		return errors.New("slack user ID is required")
	}

	if workspaces, ok := config["workspaces"].([]string); ok {
		s.Workspaces = workspaces
	}

	if channels, ok := config["channels"].([]string); ok {
		s.Channels = channels
	}

	// Initialize the Slack clients
	s.client = slack.New(s.Token)

	if s.BotToken != "" {
		s.botClient = slack.New(s.BotToken)
	}

	s.initialized = true

	return nil
}

// Validate checks if the Slack integration is properly configured
func (s *SlackIntegration) Validate() error {
	if !s.initialized {
		return errors.New("integration not initialized")
	}

	if s.Token == "" {
		return errors.New("slack token is required")
	}

	if s.UserID == "" {
		return errors.New("slack user ID is required")
	}

	return nil
}

// GetType returns the type of the integration
func (s *SlackIntegration) GetType() string {
	return "slack"
}

// GetNotifications fetches recent notifications for the user
func (s *SlackIntegration) GetNotifications(ctx context.Context) ([]SlackNotification, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	notifications := []SlackNotification{}

	// Get unread messages from channels where the user is a member
	channels, err := s.GetUserChannels(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user channels: %w", err)
	}

	for _, channel := range channels {
		if channel.UnreadCount > 0 {
			// Get recent messages for this channel
			messages, err := s.GetChannelMessages(ctx, channel.ID, time.Now().Add(-24*time.Hour))
			if err != nil {
				continue
			}

			for _, msg := range messages {
				if msg.HasMention || msg.IsStarred {
					notifications = append(notifications, SlackNotification{
						ID:        msg.ID,
						Type:      "message",
						Channel:   msg.Channel,
						Timestamp: msg.Timestamp,
						CreatedAt: msg.CreatedAt,
						User:      msg.User,
						Text:      msg.Text,
						Link:      fmt.Sprintf("https://slack.com/app_redirect?channel=%s&message_ts=%s", msg.Channel, msg.Timestamp),
					})
				}
			}
		}
	}

	return notifications, nil
}

// GetUserChannels fetches all channels where the user is a member
func (s *SlackIntegration) GetUserChannels(ctx context.Context) ([]SlackChannel, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Get all channels (public and private) where the user is a member
	params := &slack.GetConversationsParameters{
		Types:           []string{"public_channel", "private_channel", "mpim", "im"},
		ExcludeArchived: true,
		Limit:           1000,
	}

	slackChannels, cursor, err := s.client.GetConversationsContext(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversations: %w", err)
	}

	// Handle pagination if necessary
	for cursor != "" {
		params.Cursor = cursor
		moreChannels, nextCursor, err := s.client.GetConversationsContext(ctx, params)
		if err != nil {
			break
		}
		slackChannels = append(slackChannels, moreChannels...)
		cursor = nextCursor
		if cursor == "" {
			break
		}
	}

	channels := make([]SlackChannel, 0, len(slackChannels))
	for _, ch := range slackChannels {
		// Get channel info for more details
		info, err := s.client.GetConversationInfoContext(ctx, &slack.GetConversationInfoInput{
			ChannelID:         ch.ID,
			IncludeLocale:     true,
			IncludeNumMembers: true,
		})
		if err != nil {
			continue
		}

		// Get unread count
		history, err := s.client.GetConversationHistoryContext(ctx, &slack.GetConversationHistoryParameters{
			ChannelID: ch.ID,
			Limit:     1,
		})
		if err != nil {
			continue
		}

		lastActivity := time.Now()
		if len(history.Messages) > 0 {
			ts, err := parseTimestamp(history.Messages[0].Timestamp)
			if err == nil {
				lastActivity = ts
			}
		}

		createdAt := time.Unix(int64(info.Created), 0)

		channels = append(channels, SlackChannel{
			ID:           ch.ID,
			Name:         ch.Name,
			IsPrivate:    ch.IsPrivate,
			IsMember:     ch.IsMember,
			Topic:        ch.Topic.Value,
			Purpose:      ch.Purpose.Value,
			MemberCount:  info.NumMembers,
			CreatedAt:    createdAt,
			LastActivity: lastActivity,
			UnreadCount:  ch.UnreadCount,
		})
	}

	return channels, nil
}

// GetChannelMessages fetches messages from a specific channel
func (s *SlackIntegration) GetChannelMessages(ctx context.Context, channelID string, since time.Time) ([]SlackMessage, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Convert time to timestamp
	oldest := fmt.Sprintf("%f", float64(since.Unix()))

	// Get messages from the channel
	params := &slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Oldest:    oldest,
		Limit:     100,
	}

	history, err := s.client.GetConversationHistoryContext(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation history: %w", err)
	}

	messages := make([]SlackMessage, 0, len(history.Messages))
	for _, msg := range history.Messages {
		// Skip messages that don't have a user (system messages)
		if msg.User == "" {
			continue
		}

		// Parse timestamp to time.Time
		createdAt, err := parseTimestamp(msg.Timestamp)
		if err != nil {
			createdAt = time.Now() // Fallback
		}

		// Check if message has a mention of the current user
		hasMention := s.messageMentionsUser(msg.Text)

		// Get channel info
		channelInfo, err := s.client.GetConversationInfoContext(ctx, &slack.GetConversationInfoInput{
			ChannelID: channelID,
		})
		if err != nil {
			continue
		}

		// Get user info
		userInfo, err := s.client.GetUserInfoContext(ctx, msg.User)
		if err != nil {
			continue
		}

		// Process attachments
		attachments := make([]SlackAttachment, 0, len(msg.Attachments))
		for i, att := range msg.Attachments {
			attachment := SlackAttachment{
				ID:       fmt.Sprintf("%s-%d", msg.Timestamp, i),
				Title:    att.Title,
				Text:     att.Text,
				ImageURL: att.ImageURL,
			}
			attachments = append(attachments, attachment)
		}

		// Process reactions
		reactions := make([]SlackReaction, 0)
		if len(msg.Reactions) > 0 {
			for _, reaction := range msg.Reactions {
				reactions = append(reactions, SlackReaction{
					Name:  reaction.Name,
					Count: reaction.Count,
					Users: reaction.Users,
				})
			}
		}

		messages = append(messages, SlackMessage{
			ID:          msg.Timestamp, // Using timestamp as ID
			Text:        msg.Text,
			Channel:     channelID,
			ChannelName: channelInfo.Name,
			Timestamp:   msg.Timestamp,
			CreatedAt:   createdAt,
			User:        msg.User,
			UserName:    userInfo.Name,
			ThreadTS:    msg.ThreadTimestamp,
			HasMention:  hasMention,
			Attachments: attachments,
			Reactions:   reactions,
			IsStarred:   msg.IsStarred,
		})
	}

	return messages, nil
}

// GetThreadMessages fetches all messages in a thread
func (s *SlackIntegration) GetThreadMessages(ctx context.Context, channelID string, threadTS string) (*SlackThread, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Get parent message first
	params := &slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Latest:    threadTS,
		Limit:     1,
		Inclusive: true,
	}

	history, err := s.client.GetConversationHistoryContext(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get parent message: %w", err)
	}

	if len(history.Messages) == 0 {
		return nil, errors.New("parent message not found")
	}

	// Get thread replies
	repliesParams := &slack.GetConversationRepliesParameters{
		ChannelID: channelID,
		Timestamp: threadTS,
		Limit:     100,
	}

	replies, _, _, err := s.client.GetConversationRepliesContext(ctx, repliesParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get thread replies: %w", err)
	}

	// Convert the parent message
	parentMsg := history.Messages[0]
	createdAt, _ := parseTimestamp(parentMsg.Timestamp)

	// Get channel info
	channelInfo, _ := s.client.GetConversationInfoContext(ctx, &slack.GetConversationInfoInput{
		ChannelID: channelID,
	})

	// Get user info
	userInfo, _ := s.client.GetUserInfoContext(ctx, parentMsg.User)

	channelName := ""
	if channelInfo != nil {
		channelName = channelInfo.Name
	}

	userName := ""
	if userInfo != nil {
		userName = userInfo.Name
	}

	// Process parent message attachments
	parentAttachments := make([]SlackAttachment, 0, len(parentMsg.Attachments))
	for i, att := range parentMsg.Attachments {
		attachment := SlackAttachment{
			ID:       fmt.Sprintf("%s-%d", parentMsg.Timestamp, i),
			Title:    att.Title,
			Text:     att.Text,
			ImageURL: att.ImageURL,
		}
		parentAttachments = append(parentAttachments, attachment)
	}

	// Process parent message reactions
	parentReactions := make([]SlackReaction, 0)
	for _, reaction := range parentMsg.Reactions {
		parentReactions = append(parentReactions, SlackReaction{
			Name:  reaction.Name,
			Count: reaction.Count,
			Users: reaction.Users,
		})
	}

	parent := SlackMessage{
		ID:          parentMsg.Timestamp,
		Text:        parentMsg.Text,
		Channel:     channelID,
		ChannelName: channelName,
		Timestamp:   parentMsg.Timestamp,
		CreatedAt:   createdAt,
		User:        parentMsg.User,
		UserName:    userName,
		HasMention:  s.messageMentionsUser(parentMsg.Text),
		Attachments: parentAttachments,
		Reactions:   parentReactions,
		IsStarred:   parentMsg.IsStarred,
	}

	// Convert replies (skip the first one as it's the parent)
	threadReplies := make([]SlackMessage, 0, len(replies)-1)
	if len(replies) > 1 {
		for i := 1; i < len(replies); i++ {
			reply := replies[i]
			replyCreatedAt, _ := parseTimestamp(reply.Timestamp)

			// Get user info for reply
			replyUserInfo, _ := s.client.GetUserInfoContext(ctx, reply.User)
			replyUserName := ""
			if replyUserInfo != nil {
				replyUserName = replyUserInfo.Name
			}

			// Process reply attachments
			replyAttachments := make([]SlackAttachment, 0, len(reply.Attachments))
			for j, att := range reply.Attachments {
				attachment := SlackAttachment{
					ID:       fmt.Sprintf("%s-%d", reply.Timestamp, j),
					Title:    att.Title,
					Text:     att.Text,
					ImageURL: att.ImageURL,
				}
				replyAttachments = append(replyAttachments, attachment)
			}

			// Process reply reactions
			replyReactions := make([]SlackReaction, 0)
			for _, reaction := range reply.Reactions {
				replyReactions = append(replyReactions, SlackReaction{
					Name:  reaction.Name,
					Count: reaction.Count,
					Users: reaction.Users,
				})
			}

			threadReplies = append(threadReplies, SlackMessage{
				ID:          reply.Timestamp,
				Text:        reply.Text,
				Channel:     channelID,
				ChannelName: channelName,
				Timestamp:   reply.Timestamp,
				CreatedAt:   replyCreatedAt,
				User:        reply.User,
				UserName:    replyUserName,
				ThreadTS:    reply.ThreadTimestamp,
				HasMention:  s.messageMentionsUser(reply.Text),
				Attachments: replyAttachments,
				Reactions:   replyReactions,
				IsStarred:   reply.IsStarred,
			})
		}
	}

	thread := &SlackThread{
		ParentMessage: parent,
		Replies:       threadReplies,
		ReplyCount:    len(threadReplies),
		UnreadCount:   0, // We'd need additional API calls to get this
	}

	return thread, nil
}

// GetUnreadMessages fetches all unread messages for the user
func (s *SlackIntegration) GetUnreadMessages(ctx context.Context) ([]SlackMessage, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Get all channels with unread messages
	channels, err := s.GetUserChannels(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user channels: %w", err)
	}

	var unreadMessages []SlackMessage
	for _, channel := range channels {
		if channel.UnreadCount > 0 {
			// Get recent messages for this channel
			messages, err := s.GetChannelMessages(ctx, channel.ID, time.Now().Add(-7*24*time.Hour))
			if err != nil {
				continue
			}

			// Add messages to the unread list
			unreadMessages = append(unreadMessages, messages...)
		}
	}

	return unreadMessages, nil
}

// GetMentions fetches all messages that mention the user
func (s *SlackIntegration) GetMentions(ctx context.Context) ([]SlackMessage, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Get all channels
	channels, err := s.GetUserChannels(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user channels: %w", err)
	}

	var mentions []SlackMessage
	for _, channel := range channels {
		// Get recent messages for this channel
		messages, err := s.GetChannelMessages(ctx, channel.ID, time.Now().Add(-7*24*time.Hour))
		if err != nil {
			continue
		}

		// Filter for messages that mention the user
		for _, msg := range messages {
			if msg.HasMention {
				mentions = append(mentions, msg)
			}
		}
	}

	return mentions, nil
}

// SearchMessages searches for messages matching a query
func (s *SlackIntegration) SearchMessages(ctx context.Context, query string) ([]SlackMessage, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Use the search API to find messages
	searchParams := &slack.SearchParameters{
		Sort:          "timestamp",
		SortDirection: "desc",
		Count:         100,
	}

	searchResults, err := s.client.SearchMessagesContext(ctx, query, *searchParams)
	if err != nil {
		return nil, fmt.Errorf("failed to search messages: %w", err)
	}

	messages := make([]SlackMessage, 0, len(searchResults.Matches))
	for _, match := range searchResults.Matches {
		createdAt, _ := parseTimestamp(match.Timestamp)

		// Get channel info
		channelInfo, err := s.client.GetConversationInfoContext(ctx, &slack.GetConversationInfoInput{
			ChannelID: match.Channel.ID,
		})
		if err != nil {
			continue
		}

		// Get user info
		userInfo, err := s.client.GetUserInfoContext(ctx, match.User)
		if err != nil {
			continue
		}

		messages = append(messages, SlackMessage{
			ID:          match.Timestamp,
			Text:        match.Text,
			Channel:     match.Channel.ID,
			ChannelName: channelInfo.Name,
			Timestamp:   match.Timestamp,
			CreatedAt:   createdAt,
			User:        match.User,
			UserName:    userInfo.Name,
			ThreadTS:    "",
			HasMention:  s.messageMentionsUser(match.Text),
		})
	}

	return messages, nil
}

// GetUserInfo fetches information about a Slack user
func (s *SlackIntegration) GetUserInfo(ctx context.Context, userID string) (*SlackUser, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	userInfo, err := s.client.GetUserInfoContext(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	presence, err := s.client.GetUserPresenceContext(ctx, userID)
	if err != nil {
		presence = &slack.UserPresence{
			Presence: "unknown",
		}
	}

	return &SlackUser{
		ID:       userInfo.ID,
		Name:     userInfo.Name,
		RealName: userInfo.RealName,
		Email:    userInfo.Profile.Email,
		Avatar:   userInfo.Profile.Image192,
		Status:   userInfo.Profile.StatusText,
		Presence: presence.Presence,
		IsBot:    userInfo.IsBot,
	}, nil
}

// GetGroupAdditions fetches information about recent group/channel additions
func (s *SlackIntegration) GetGroupAdditions(ctx context.Context, since time.Time) ([]SlackNotification, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Convert time to timestamp
	oldest := fmt.Sprintf("%f", float64(since.Unix()))

	// Get recent channel events with user_change events
	channels, err := s.GetUserChannels(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user channels: %w", err)
	}

	var notifications []SlackNotification

	for _, channel := range channels {
		// Look for member_joined_channel events in the conversation history
		params := &slack.GetConversationHistoryParameters{
			ChannelID: channel.ID,
			Oldest:    oldest,
			Limit:     100,
		}

		history, err := s.client.GetConversationHistoryContext(ctx, params)
		if err != nil {
			continue
		}

		for _, msg := range history.Messages {
			// Check for channel join messages
			if msg.SubType == "channel_join" || msg.SubType == "group_join" {
				createdAt, _ := parseTimestamp(msg.Timestamp)

				notifications = append(notifications, SlackNotification{
					ID:        msg.Timestamp,
					Type:      "channel_join",
					Channel:   channel.ID,
					Timestamp: msg.Timestamp,
					CreatedAt: createdAt,
					User:      msg.User,
					Text:      msg.Text,
					Link:      fmt.Sprintf("https://slack.com/app_redirect?channel=%s&message_ts=%s", channel.ID, msg.Timestamp),
				})
			}
		}
	}

	return notifications, nil
}

// GetContextInChat fetches context (surrounding messages) for a specific message
func (s *SlackIntegration) GetContextInChat(ctx context.Context, channelID string, messageTS string, contextSize int) ([]SlackMessage, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Parse the timestamp to get the approximate time
	_, err := parseTimestamp(messageTS)
	if err != nil {
		return nil, fmt.Errorf("failed to parse timestamp: %w", err)
	}

	// Get messages from before the target message
	beforeParams := &slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Latest:    messageTS,
		Limit:     contextSize,
		Inclusive: false,
	}

	beforeHistory, err := s.client.GetConversationHistoryContext(ctx, beforeParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation history before message: %w", err)
	}

	// Get the target message
	targetParams := &slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Latest:    messageTS,
		Limit:     1,
		Inclusive: true,
	}

	targetHistory, err := s.client.GetConversationHistoryContext(ctx, targetParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get target message: %w", err)
	}

	// Get messages from after the target message
	afterParams := &slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Oldest:    messageTS,
		Limit:     contextSize,
		Inclusive: false,
	}

	afterHistory, err := s.client.GetConversationHistoryContext(ctx, afterParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation history after message: %w", err)
	}

	// Combine all messages and sort by timestamp
	var allMessages []slack.Message
	allMessages = append(allMessages, beforeHistory.Messages...)
	if len(targetHistory.Messages) > 0 {
		allMessages = append(allMessages, targetHistory.Messages[0])
	}
	allMessages = append(allMessages, afterHistory.Messages...)

	// Convert to our message type
	messages := make([]SlackMessage, 0, len(allMessages))

	// Get channel info once
	channelInfo, err := s.client.GetConversationInfoContext(ctx, &slack.GetConversationInfoInput{
		ChannelID: channelID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get channel info: %w", err)
	}

	channelName := channelInfo.Name

	for _, msg := range allMessages {
		// Skip messages that don't have a user (system messages)
		if msg.User == "" {
			continue
		}

		// Parse timestamp to time.Time
		createdAt, err := parseTimestamp(msg.Timestamp)
		if err != nil {
			createdAt = time.Now() // Fallback
		}

		// Get user info
		userInfo, err := s.client.GetUserInfoContext(ctx, msg.User)
		if err != nil {
			continue
		}

		// Process attachments
		attachments := make([]SlackAttachment, 0, len(msg.Attachments))
		for i, att := range msg.Attachments {
			attachment := SlackAttachment{
				ID:       fmt.Sprintf("%s-%d", msg.Timestamp, i),
				Title:    att.Title,
				Text:     att.Text,
				ImageURL: att.ImageURL,
			}
			attachments = append(attachments, attachment)
		}

		messages = append(messages, SlackMessage{
			ID:          msg.Timestamp,
			Text:        msg.Text,
			Channel:     channelID,
			ChannelName: channelName,
			Timestamp:   msg.Timestamp,
			CreatedAt:   createdAt,
			User:        msg.User,
			UserName:    userInfo.Name,
			ThreadTS:    msg.ThreadTimestamp,
			HasMention:  s.messageMentionsUser(msg.Text),
			Attachments: attachments,
			IsStarred:   msg.IsStarred,
		})
	}

	return messages, nil
}

// Helper function to parse Slack timestamp
func parseTimestamp(timestamp string) (time.Time, error) {
	parts := strings.Split(timestamp, ".")
	if len(parts) != 2 {
		return time.Time{}, errors.New("invalid timestamp format")
	}

	seconds, err := parseInt64(parts[0])
	if err != nil {
		return time.Time{}, err
	}

	microseconds, err := parseInt64(parts[1])
	if err != nil {
		return time.Time{}, err
	}

	// Convert to nanoseconds and add to the seconds
	nanoseconds := microseconds * 1000

	return time.Unix(seconds, nanoseconds), nil
}

// Helper function to check if a message mentions the user
func (s *SlackIntegration) messageMentionsUser(text string) bool {
	userMention := fmt.Sprintf("<@%s>", s.UserID)
	return strings.Contains(text, userMention)
}

// Helper function to parse int64
func parseInt64(s string) (int64, error) {
	var n int64
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

// NewSlackIntegration creates a new Slack integration instance
func NewSlackIntegration(name string) *SlackIntegration {
	return &SlackIntegration{
		Name: name,
	}
}

// SendMessage sends a message to a Slack channel
func (s *SlackIntegration) SendMessage(ctx context.Context, channelID string, text string) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}

	// Determine which client to use (bot client if available, otherwise user client)
	client := s.client
	if s.botClient != nil {
		client = s.botClient
	}

	// Send the message
	_, timestamp, err := client.PostMessageContext(ctx, channelID,
		slack.MsgOptionText(text, false))
	if err != nil {
		return "", fmt.Errorf("failed to send message: %w", err)
	}

	return timestamp, nil
}

// SendThreadReply sends a reply to a thread in a Slack channel
func (s *SlackIntegration) SendThreadReply(ctx context.Context, channelID string, threadTS string, text string) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}

	// Determine which client to use (bot client if available, otherwise user client)
	client := s.client
	if s.botClient != nil {
		client = s.botClient
	}

	// Send the thread reply
	_, timestamp, err := client.PostMessageContext(ctx, channelID,
		slack.MsgOptionText(text, false),
		slack.MsgOptionTS(threadTS))
	if err != nil {
		return "", fmt.Errorf("failed to send thread reply: %w", err)
	}

	return timestamp, nil
}

// UploadFile uploads a file to a Slack channel
func (s *SlackIntegration) UploadFile(ctx context.Context, channelID string, filePath string, title string) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}

	// Determine which client to use (bot client if available, otherwise user client)
	client := s.client
	if s.botClient != nil {
		client = s.botClient
	}

	// Upload the file using the v1 API which is more broadly compatible
	params := slack.FileUploadParameters{
		Channels: []string{channelID},
		File:     filePath,
		Title:    title,
	}

	file, err := client.UploadFileContext(ctx, params)
	if err != nil {
		// If v1 fails, try v2 with the correct parameters structure
		v2params := slack.UploadFileV2Parameters{
			Channel: channelID,
			File:    filePath,
			Title:   title,
		}

		fileV2, err := client.UploadFileV2Context(ctx, v2params)
		if err != nil {
			return "", fmt.Errorf("failed to upload file: %w", err)
		}

		return fileV2.ID, nil
	}

	return file.ID, nil
}

// AddReaction adds a reaction to a message
func (s *SlackIntegration) AddReaction(ctx context.Context, channelID string, timestamp string, emoji string) error {
	if err := s.Validate(); err != nil {
		return err
	}

	// Add the reaction
	err := s.client.AddReactionContext(ctx, emoji, slack.ItemRef{
		Channel:   channelID,
		Timestamp: timestamp,
	})
	if err != nil {
		return fmt.Errorf("failed to add reaction: %w", err)
	}

	return nil
}

// GetUserStatus fetches a user's status
func (s *SlackIntegration) GetUserStatus(ctx context.Context, userID string) (string, string, error) {
	if err := s.Validate(); err != nil {
		return "", "", err
	}

	// Get user info
	userInfo, err := s.client.GetUserInfoContext(ctx, userID)
	if err != nil {
		return "", "", fmt.Errorf("failed to get user info: %w", err)
	}

	// Get user presence
	presence, err := s.client.GetUserPresenceContext(ctx, userID)
	if err != nil {
		return userInfo.Profile.StatusText, "unknown", nil
	}

	return userInfo.Profile.StatusText, presence.Presence, nil
}

// MarkMessageRead marks a message as read
func (s *SlackIntegration) MarkMessageRead(ctx context.Context, channelID string, timestamp string) error {
	if err := s.Validate(); err != nil {
		return err
	}

	// Mark the channel as read up to the specified message
	err := s.client.MarkConversationContext(ctx, channelID, timestamp)
	if err != nil {
		return fmt.Errorf("failed to mark conversation as read: %w", err)
	}

	return nil
}

// GetStarredItems fetches starred items for the user
func (s *SlackIntegration) GetStarredItems(ctx context.Context) ([]SlackMessage, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Get starred items - the library doesn't have ListStarsParameters
	// so we'll use the simpler method
	starredItems, _, err := s.client.GetStarred(slack.NewStarsParameters())
	if err != nil {
		return nil, fmt.Errorf("failed to list starred items: %w", err)
	}

	messages := make([]SlackMessage, 0)
	for _, item := range starredItems {
		// We only care about messages
		if item.Type != "message" {
			continue
		}

		// Parse timestamp to time.Time
		createdAt, err := parseTimestamp(item.Message.Timestamp)
		if err != nil {
			createdAt = time.Now() // Fallback
		}

		// Get channel info
		channelInfo, err := s.client.GetConversationInfoContext(ctx, &slack.GetConversationInfoInput{
			ChannelID: item.Channel,
		})
		if err != nil {
			continue
		}

		// Get user info
		userInfo, err := s.client.GetUserInfoContext(ctx, item.Message.User)
		if err != nil {
			continue
		}

		messages = append(messages, SlackMessage{
			ID:          item.Message.Timestamp,
			Text:        item.Message.Text,
			Channel:     item.Channel,
			ChannelName: channelInfo.Name,
			Timestamp:   item.Message.Timestamp,
			CreatedAt:   createdAt,
			User:        item.Message.User,
			UserName:    userInfo.Name,
			ThreadTS:    item.Message.ThreadTimestamp,
			HasMention:  s.messageMentionsUser(item.Message.Text),
			IsStarred:   true,
		})
	}

	return messages, nil
}

// GetWorkspaceUsers gets a list of all users in the workspace
func (s *SlackIntegration) GetWorkspaceUsers(ctx context.Context) ([]SlackUser, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Get all users
	slackUsers, err := s.client.GetUsersContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	users := make([]SlackUser, 0, len(slackUsers))
	for _, user := range slackUsers {
		// Skip deleted users
		if user.Deleted {
			continue
		}

		users = append(users, SlackUser{
			ID:       user.ID,
			Name:     user.Name,
			RealName: user.RealName,
			Email:    user.Profile.Email,
			Avatar:   user.Profile.Image192,
			Status:   user.Profile.StatusText,
			Presence: "unknown", // Would need separate API call for each user
			IsBot:    user.IsBot,
		})
	}

	return users, nil
}

// WatchForMessages starts a real-time messaging session to watch for new messages
// This is a more advanced feature that would typically be implemented using WebSockets
// with the Slack RTM API. This is just a stub for how it might be implemented.
func (s *SlackIntegration) WatchForMessages(ctx context.Context, callbackFunc func(SlackMessage)) error {
	if err := s.Validate(); err != nil {
		return err
	}

	// This would normally use the RTM API, but we're just showing the structure
	rtm := s.client.NewRTM()
	go rtm.ManageConnection()

	// This is a simplified example of how you might process events
	go func() {
		for {
			select {
			case <-ctx.Done():
				rtm.Disconnect()
				return
			case msg := <-rtm.IncomingEvents:
				switch ev := msg.Data.(type) {
				case *slack.MessageEvent:
					// Convert to our message type
					createdAt, _ := parseTimestamp(ev.Timestamp)

					// Get channel info
					channelInfo, err := s.client.GetConversationInfoContext(ctx, &slack.GetConversationInfoInput{
						ChannelID: ev.Channel,
					})
					if err != nil {
						continue
					}

					// Get user info
					userInfo, err := s.client.GetUserInfoContext(ctx, ev.User)
					if err != nil {
						continue
					}

					message := SlackMessage{
						ID:          ev.Timestamp,
						Text:        ev.Text,
						Channel:     ev.Channel,
						ChannelName: channelInfo.Name,
						Timestamp:   ev.Timestamp,
						CreatedAt:   createdAt,
						User:        ev.User,
						UserName:    userInfo.Name,
						ThreadTS:    ev.ThreadTimestamp,
						HasMention:  s.messageMentionsUser(ev.Text),
					}

					callbackFunc(message)
				}
			}
		}
	}()

	return nil
}

// GetWorkspaceChannels gets a list of all public channels in the workspace
func (s *SlackIntegration) GetWorkspaceChannels(ctx context.Context) ([]SlackChannel, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Get all public channels
	params := &slack.GetConversationsParameters{
		Types:           []string{"public_channel"},
		ExcludeArchived: true,
		Limit:           1000,
	}

	slackChannels, cursor, err := s.client.GetConversationsContext(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversations: %w", err)
	}

	// Handle pagination if necessary
	for cursor != "" {
		params.Cursor = cursor
		moreChannels, nextCursor, err := s.client.GetConversationsContext(ctx, params)
		if err != nil {
			break
		}
		slackChannels = append(slackChannels, moreChannels...)
		cursor = nextCursor
		if cursor == "" {
			break
		}
	}

	channels := make([]SlackChannel, 0, len(slackChannels))
	for _, ch := range slackChannels {
		// Get channel info for more details
		info, err := s.client.GetConversationInfoContext(ctx, &slack.GetConversationInfoInput{
			ChannelID:         ch.ID,
			IncludeLocale:     true,
			IncludeNumMembers: true,
		})
		if err != nil {
			continue
		}

		createdAt := time.Unix(int64(info.Created), 0)

		channels = append(channels, SlackChannel{
			ID:           ch.ID,
			Name:         ch.Name,
			IsPrivate:    ch.IsPrivate,
			IsMember:     ch.IsMember,
			Topic:        ch.Topic.Value,
			Purpose:      ch.Purpose.Value,
			MemberCount:  info.NumMembers,
			CreatedAt:    createdAt,
			LastActivity: createdAt, // Would need additional API call to get this accurately
			UnreadCount:  0,         // Would need additional API call to get this accurately
		})
	}

	return channels, nil
}

// JoinChannel joins a channel
func (s *SlackIntegration) JoinChannel(ctx context.Context, channelID string) error {
	if err := s.Validate(); err != nil {
		return err
	}

	// Join the channel
	_, _, _, err := s.client.JoinConversationContext(ctx, channelID)
	if err != nil {
		return fmt.Errorf("failed to join channel: %w", err)
	}

	return nil
}

// LeaveChannel leaves a channel
func (s *SlackIntegration) LeaveChannel(ctx context.Context, channelID string) error {
	if err := s.Validate(); err != nil {
		return err
	}

	// Leave the channel
	_, err := s.client.LeaveConversationContext(ctx, channelID)
	if err != nil {
		return fmt.Errorf("failed to leave channel: %w", err)
	}

	return nil
}

// CreateChannel creates a new channel
func (s *SlackIntegration) CreateChannel(ctx context.Context, name string, isPrivate bool) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	// Create the channel
	channel, err := s.client.CreateConversationContext(ctx, slack.CreateConversationParams{
		ChannelName: name,
		IsPrivate:   isPrivate,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create channel: %w", err)
	}

	return channel.ID, nil
}

// InviteToChannel invites a user to a channel
func (s *SlackIntegration) InviteToChannel(ctx context.Context, channelID string, userID string) error {
	if err := s.Validate(); err != nil {
		return err
	}

	// Invite the user
	_, err := s.client.InviteUsersToConversationContext(ctx, channelID, userID)
	if err != nil {
		return fmt.Errorf("failed to invite user to channel: %w", err)
	}

	return nil
}
