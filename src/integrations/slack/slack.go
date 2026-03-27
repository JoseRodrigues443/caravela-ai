package integrations

import (
	"caravela-ai/src/integrations"
	fakergenerator "caravela-ai/src/integrations/faker"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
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
	dryRun      bool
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

// createHTTPClient creates an HTTP client with sensible timeout values
func createHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 10 * time.Second,
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
		},
	}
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

	// Initialize the Slack clients with custom HTTP client that has reasonable timeouts
	s.client = slack.New(
		s.Token,
		slack.OptionHTTPClient(createHTTPClient()),
	)

	if s.BotToken != "" {
		s.botClient = slack.New(
			s.BotToken,
			slack.OptionHTTPClient(createHTTPClient()),
		)
	}

	s.initialized = true

	return nil
}

// GetWorkspaceChannels gets a list of all public channels in the workspace
func (s *SlackIntegration) GetWorkspaceChannels(ctx context.Context) ([]SlackChannel, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	channelsCtx, channelsCancel := context.WithTimeout(ctx, 20*time.Second)
	defer channelsCancel()

	// Get all public channels
	params := &slack.GetConversationsParameters{
		Types:           []string{"public_channel"},
		ExcludeArchived: true,
		Limit:           200,
	}

	slackChannels, cursor, err := s.client.GetConversationsContext(channelsCtx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversations: %w", err)
	}

	// Limit pagination to avoid timeouts
	maxPages := 3
	pageCount := 1

	// Handle pagination if necessary
	for cursor != "" && pageCount < maxPages {
		// Add a delay between pagination requests
		time.Sleep(200 * time.Millisecond)

		// Create a new context for each pagination request
		paginationCtx, paginationCancel := context.WithTimeout(ctx, 10*time.Second)

		params.Cursor = cursor
		moreChannels, nextCursor, err := s.client.GetConversationsContext(paginationCtx, params)
		paginationCancel()

		if err != nil {
			break
		}
		slackChannels = append(slackChannels, moreChannels...)
		cursor = nextCursor
		pageCount++
		if cursor == "" {
			break
		}
	}

	channels := make([]SlackChannel, 0, len(slackChannels))

	// Limit the number of channels to process detailed info for
	maxChannelsForInfo := 50
	if len(slackChannels) > maxChannelsForInfo {
		slackChannels = slackChannels[:maxChannelsForInfo]
	}

	for _, ch := range slackChannels {
		// Add a small delay between API calls
		time.Sleep(50 * time.Millisecond)

		// Create a separate timeout context for each channel info call
		infoCtx, infoCancel := context.WithTimeout(ctx, 5*time.Second)

		// Get channel info for more details
		info, err := s.client.GetConversationInfoContext(infoCtx, &slack.GetConversationInfoInput{
			ChannelID:         ch.ID,
			IncludeLocale:     true,
			IncludeNumMembers: true,
		})
		infoCancel()

		if err != nil {
			// Even if we can't get detailed info, include the channel with basic details
			channels = append(channels, SlackChannel{
				ID:        ch.ID,
				Name:      ch.Name,
				IsPrivate: ch.IsPrivate,
				IsMember:  ch.IsMember,
				Topic:     ch.Topic.Value,
				Purpose:   ch.Purpose.Value,
			})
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

	// Create a timeout context for the API call
	joinCtx, joinCancel := context.WithTimeout(ctx, 10*time.Second)
	defer joinCancel()

	// Join the channel
	_, _, _, err := s.client.JoinConversationContext(joinCtx, channelID)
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

	// Create a timeout context for the API call
	leaveCtx, leaveCancel := context.WithTimeout(ctx, 10*time.Second)
	defer leaveCancel()

	// Leave the channel
	_, err := s.client.LeaveConversationContext(leaveCtx, channelID)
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

	// Create a timeout context for the API call
	createCtx, createCancel := context.WithTimeout(ctx, 10*time.Second)
	defer createCancel()

	// Create the channel
	channel, err := s.client.CreateConversationContext(createCtx, slack.CreateConversationParams{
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

	// Create a timeout context for the API call
	inviteCtx, inviteCancel := context.WithTimeout(ctx, 10*time.Second)
	defer inviteCancel()

	// Invite the user
	_, err := s.client.InviteUsersToConversationContext(inviteCtx, channelID, userID)
	if err != nil {
		return fmt.Errorf("failed to invite user to channel: %w", err)
	}

	return nil
}

// GetStarredItems fetches starred items for the user
func (s *SlackIntegration) GetStarredItems(ctx context.Context) ([]SlackMessage, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	_, starredCancel := context.WithTimeout(ctx, 15*time.Second)
	defer starredCancel()

	// Get starred items - the library doesn't have ListStarsParameters
	// so we'll use the simpler method with a small limit
	params := slack.NewStarsParameters()
	params.Count = 20 // Limit the number of items

	starredItems, _, err := s.client.GetStarred(params)
	if err != nil {
		return nil, fmt.Errorf("failed to list starred items: %w", err)
	}

	messages := make([]SlackMessage, 0)

	// Limit the number of items to process
	maxItems := 10
	if len(starredItems) > maxItems {
		starredItems = starredItems[:maxItems]
	}

	// Cache for channel and user info
	channelInfoCache := make(map[string]*slack.Channel)
	userInfoCache := make(map[string]*slack.User)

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

		// Check if we have cached channel info
		var channelInfo *slack.Channel
		var ok bool

		if channelInfo, ok = channelInfoCache[item.Channel]; !ok {
			// Add a delay between API calls
			time.Sleep(50 * time.Millisecond)

			channelInfoCtx, channelInfoCancel := context.WithTimeout(ctx, 3*time.Second)
			// Get channel info
			channelInfo, err := s.client.GetConversationInfoContext(channelInfoCtx, &slack.GetConversationInfoInput{
				ChannelID: item.Channel,
			})
			channelInfoCancel()

			if err != nil {
				continue
			}

			// Cache the channel info
			channelInfoCache[item.Channel] = channelInfo
		}

		// Check if we have cached user info
		var userInfo *slack.User

		if userInfo, ok = userInfoCache[item.Message.User]; !ok {
			// Add a delay between API calls
			time.Sleep(50 * time.Millisecond)

			userInfoCtx, userInfoCancel := context.WithTimeout(ctx, 3*time.Second)
			// Get user info
			userInfo, err := s.client.GetUserInfoContext(userInfoCtx, item.Message.User)
			userInfoCancel()

			if err != nil {
				continue
			}

			// Cache the user info
			userInfoCache[item.Message.User] = userInfo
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

	// Create a timeout context for the API call
	usersCtx, usersCancel := context.WithTimeout(ctx, 15*time.Second)
	defer usersCancel()

	// Get all users
	slackUsers, err := s.client.GetUsersContext(usersCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	// Limit the number of users to process
	maxUsers := 100
	if len(slackUsers) > maxUsers {
		slackUsers = slackUsers[:maxUsers]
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
				if err := rtm.Disconnect(); err != nil {
					log.Printf("Error disconnecting RTM: %v", err)
				}
				return
			case msg := <-rtm.IncomingEvents:
				switch ev := msg.Data.(type) {
				case *slack.MessageEvent:
					// Convert to our message type
					createdAt, _ := parseTimestamp(ev.Timestamp)

					// Get channel info with timeout
					channelInfoCtx, channelInfoCancel := context.WithTimeout(context.Background(), 5*time.Second)
					channelInfo, err := s.client.GetConversationInfoContext(channelInfoCtx, &slack.GetConversationInfoInput{
						ChannelID: ev.Channel,
					})
					channelInfoCancel()

					if err != nil {
						continue
					}

					// Get user info with timeout
					userInfoCtx, userInfoCancel := context.WithTimeout(context.Background(), 5*time.Second)
					userInfo, err := s.client.GetUserInfoContext(userInfoCtx, ev.User)
					userInfoCancel()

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

// GetSchema returns the configuration schema for Slack integration
func (s *SlackIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "slack",
		Name:        "Slack",
		Description: "Connect to Slack workspaces to track messages, channels, and notifications",
		Category:    integrations.IntegrationCategoryCommunication,
		Icon:        "slack",
		Fields: []integrations.IntegrationField{
			{
				Name:        "user_id",
				Label:       "User ID",
				Type:        "text",
				Required:    true,
				Description: "Your Slack user ID",
				Placeholder: "U01ABCD1234",
				Validation: &integrations.FieldValidation{
					MinLength:    8,
					Pattern:      "^U[A-Z0-9]{8,}$",
					ErrorMessage: "Invalid Slack user ID format",
				},
			},
			{
				Name:        "workspaces",
				Label:       "Workspaces",
				Type:        "multiselect",
				Required:    false,
				Description: "Slack workspaces to monitor (optional)",
				Placeholder: "Select workspaces",
			},
			{
				Name:        "channels",
				Label:       "Channels",
				Type:        "multiselect",
				Required:    false,
				Description: "Specific channels to monitor (optional)",
				Placeholder: "Select channels",
			},
		},
		Credentials: []integrations.IntegrationCredential{
			{
				Name:        "token",
				Label:       "User Token",
				Type:        "token",
				Required:    true,
				Description: "Slack user token (xoxp-...)",
				Placeholder: "xoxp-xxxxxxxxxxxxxxxxxxxx",
				Validation: &integrations.FieldValidation{
					MinLength:    20,
					Pattern:      "^xoxp-[a-zA-Z0-9-]+$",
					ErrorMessage: "Invalid Slack user token format",
				},
			},
			{
				Name:        "bot_token",
				Label:       "Bot Token",
				Type:        "token",
				Required:    false,
				Description: "Slack bot token (xoxb-...) for enhanced functionality",
				Placeholder: "xoxb-xxxxxxxxxxxxxxxxxxxx",
				Validation: &integrations.FieldValidation{
					MinLength:    20,
					Pattern:      "^xoxb-[a-zA-Z0-9-]+$",
					ErrorMessage: "Invalid Slack bot token format",
				},
			},
		},
	}
}

// SetDryRun sets the dry run mode for the integration
func (s *SlackIntegration) SetDryRun(dryRun bool) {
	s.dryRun = dryRun
}

// GetSlackNotifications fetches recent notifications for the user
func (s *SlackIntegration) GetSlackNotifications(ctx context.Context) ([]SlackNotification, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	notifications := []SlackNotification{}

	// Get unread messages from channels where the user is a member
	channels, err := s.GetUserChannels(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user channels: %w", err)
	}

	// Limit the number of channels to process to avoid timeouts
	maxChannels := 10
	if len(channels) > maxChannels {
		channels = channels[:maxChannels]
	}

	for _, channel := range channels {
		if channel.UnreadCount > 0 {
			// Get recent messages for this channel with a shorter time window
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

	// Limit context size to avoid excessive API calls
	if contextSize > 10 {
		contextSize = 10
	}

	// Create timeout contexts for API calls
	beforeCtx, beforeCancel := context.WithTimeout(ctx, 8*time.Second)
	defer beforeCancel()

	// Get messages from before the target message
	beforeParams := &slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Latest:    messageTS,
		Limit:     contextSize,
		Inclusive: false,
	}

	beforeHistory, err := s.client.GetConversationHistoryContext(beforeCtx, beforeParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation history before message: %w", err)
	}

	// Add a delay between API calls
	time.Sleep(100 * time.Millisecond)

	targetCtx, targetCancel := context.WithTimeout(ctx, 5*time.Second)
	defer targetCancel()

	// Get the target message
	targetParams := &slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Latest:    messageTS,
		Limit:     1,
		Inclusive: true,
	}

	targetHistory, err := s.client.GetConversationHistoryContext(targetCtx, targetParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get target message: %w", err)
	}

	// Add a delay between API calls
	time.Sleep(100 * time.Millisecond)

	afterCtx, afterCancel := context.WithTimeout(ctx, 8*time.Second)
	defer afterCancel()

	// Get messages from after the target message
	afterParams := &slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Oldest:    messageTS,
		Limit:     contextSize,
		Inclusive: false,
	}

	afterHistory, err := s.client.GetConversationHistoryContext(afterCtx, afterParams)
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
	channelInfoCtx, channelInfoCancel := context.WithTimeout(ctx, 5*time.Second)
	channelInfo, err := s.client.GetConversationInfoContext(channelInfoCtx, &slack.GetConversationInfoInput{
		ChannelID: channelID,
	})
	channelInfoCancel()

	if err != nil {
		return nil, fmt.Errorf("failed to get channel info: %w", err)
	}

	channelName := channelInfo.Name

	// Cache for user info to avoid repeated API calls
	userInfoCache := make(map[string]*slack.User)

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

		// Check if we already have user info cached
		var userInfo *slack.User
		var ok bool

		if userInfo, ok = userInfoCache[msg.User]; !ok {
			// Add a delay between user info API calls
			time.Sleep(50 * time.Millisecond)

			userInfoCtx, userInfoCancel := context.WithTimeout(ctx, 3*time.Second)
			// Get user info
			userInfo, err = s.client.GetUserInfoContext(userInfoCtx, msg.User)
			userInfoCancel()

			if err != nil {
				continue
			}

			// Cache the user info
			userInfoCache[msg.User] = userInfo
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

	// Create a timeout context for the API call
	sendCtx, sendCancel := context.WithTimeout(ctx, 10*time.Second)
	defer sendCancel()

	// Determine which client to use (bot client if available, otherwise user client)
	client := s.client
	if s.botClient != nil {
		client = s.botClient
	}

	// Send the message
	_, timestamp, err := client.PostMessageContext(sendCtx, channelID,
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

	// Create a timeout context for the API call
	replyCtx, replyCancel := context.WithTimeout(ctx, 10*time.Second)
	defer replyCancel()

	// Determine which client to use (bot client if available, otherwise user client)
	client := s.client
	if s.botClient != nil {
		client = s.botClient
	}

	// Send the thread reply
	_, timestamp, err := client.PostMessageContext(replyCtx, channelID,
		slack.MsgOptionText(text, false),
		slack.MsgOptionTS(threadTS))
	if err != nil {
		return "", fmt.Errorf("failed to send thread reply: %w", err)
	}

	return timestamp, nil
}

// AddReaction adds a reaction to a message
func (s *SlackIntegration) AddReaction(ctx context.Context, channelID string, timestamp string, emoji string) error {
	if err := s.Validate(); err != nil {
		return err
	}

	// Create a timeout context for the API call
	reactionCtx, reactionCancel := context.WithTimeout(ctx, 8*time.Second)
	defer reactionCancel()

	// Add the reaction
	err := s.client.AddReactionContext(reactionCtx, emoji, slack.ItemRef{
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

	// Create timeout contexts for API calls
	userInfoCtx, userInfoCancel := context.WithTimeout(ctx, 8*time.Second)
	defer userInfoCancel()

	// Get user info
	userInfo, err := s.client.GetUserInfoContext(userInfoCtx, userID)
	if err != nil {
		return "", "", fmt.Errorf("failed to get user info: %w", err)
	}

	presenceCtx, presenceCancel := context.WithTimeout(ctx, 5*time.Second)
	defer presenceCancel()

	presence, err := s.client.GetUserPresenceContext(presenceCtx, userID)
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

	// Create a timeout context for the API call
	markReadCtx, markReadCancel := context.WithTimeout(ctx, 8*time.Second)
	defer markReadCancel()

	// Mark the channel as read up to the specified message
	err := s.client.MarkConversationContext(markReadCtx, channelID, timestamp)
	if err != nil {
		return fmt.Errorf("failed to mark conversation as read: %w", err)
	}

	return nil
}

// GetUserChannels fetches all channels where the user is a member
func (s *SlackIntegration) GetUserChannels(ctx context.Context) ([]SlackChannel, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	var channels []SlackChannel

	// Instead of using conversations.list, use the more specific API endpoints
	// for better compatibility with non-Enterprise Grid workspaces

	// 1. Get public channels
	publicChannels, err := s.getPublicChannels(ctx)
	if err == nil {
		channels = append(channels, publicChannels...)
	}

	// 2. Get private channels
	privateChannels, err := s.getPrivateChannels(ctx)
	if err == nil {
		channels = append(channels, privateChannels...)
	}

	// 3. Get direct messages
	directMessages, err := s.getDirectMessages(ctx)
	if err == nil {
		channels = append(channels, directMessages...)
	}

	// 4. Get group direct messages
	groupDirectMessages, err := s.getGroupDirectMessages(ctx)
	if err == nil {
		channels = append(channels, groupDirectMessages...)
	}

	return channels, nil
}

// getPublicChannels fetches public channels
func (s *SlackIntegration) getPublicChannels(ctx context.Context) ([]SlackChannel, error) {
	params := &slack.GetConversationsParameters{
		Types:           []string{"public_channel"},
		ExcludeArchived: true,
		Limit:           200,
	}

	return s.fetchChannelsWithParams(ctx, params)
}

// getPrivateChannels fetches private channels
func (s *SlackIntegration) getPrivateChannels(ctx context.Context) ([]SlackChannel, error) {
	params := &slack.GetConversationsParameters{
		Types:           []string{"private_channel"},
		ExcludeArchived: true,
		Limit:           200,
	}

	return s.fetchChannelsWithParams(ctx, params)
}

// getDirectMessages fetches direct messages
func (s *SlackIntegration) getDirectMessages(ctx context.Context) ([]SlackChannel, error) {
	params := &slack.GetConversationsParameters{
		Types:           []string{"im"},
		ExcludeArchived: true,
		Limit:           200,
	}

	return s.fetchChannelsWithParams(ctx, params)
}

// getGroupDirectMessages fetches group direct messages
func (s *SlackIntegration) getGroupDirectMessages(ctx context.Context) ([]SlackChannel, error) {
	params := &slack.GetConversationsParameters{
		Types:           []string{"mpim"},
		ExcludeArchived: true,
		Limit:           200,
	}

	return s.fetchChannelsWithParams(ctx, params)
}

// fetchChannelsWithParams fetches channels using the provided parameters
func (s *SlackIntegration) fetchChannelsWithParams(ctx context.Context, params *slack.GetConversationsParameters) ([]SlackChannel, error) {
	// Create a new timeout context to limit the time spent on this API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	slackChannels, cursor, err := s.client.GetConversationsContext(ctxWithTimeout, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversations: %w", err)
	}

	// Limit pagination to avoid timeouts
	maxPages := 3
	pageCount := 1

	// Handle pagination if necessary
	for cursor != "" && pageCount < maxPages {
		params.Cursor = cursor
		moreChannels, nextCursor, err := s.client.GetConversationsContext(ctxWithTimeout, params)
		if err != nil {
			break
		}
		slackChannels = append(slackChannels, moreChannels...)
		cursor = nextCursor
		pageCount++
		if cursor == "" {
			break
		}
	}

	channels := make([]SlackChannel, 0, len(slackChannels))
	for _, ch := range slackChannels {
		// Add a short delay between API calls to avoid rate limiting
		time.Sleep(50 * time.Millisecond)

		// Get channel info for more details
		// Create a separate timeout context for each channel info call
		infoCtx, infoCancel := context.WithTimeout(ctx, 5*time.Second)
		info, err := s.client.GetConversationInfoContext(infoCtx, &slack.GetConversationInfoInput{
			ChannelID:         ch.ID,
			IncludeLocale:     true,
			IncludeNumMembers: true,
		})
		infoCancel()

		if err != nil {
			// If we can't get the info, still add the channel with basic details
			channels = append(channels, SlackChannel{
				ID:           ch.ID,
				Name:         ch.Name,
				IsPrivate:    ch.IsPrivate,
				IsMember:     ch.IsMember,
				Topic:        ch.Topic.Value,
				Purpose:      ch.Purpose.Value,
				MemberCount:  0,
				CreatedAt:    time.Now(),
				LastActivity: time.Now(),
				UnreadCount:  ch.UnreadCount,
			})
			continue
		}

		// Create a separate timeout context for history call
		historyCtx, historyCancel := context.WithTimeout(ctx, 5*time.Second)
		// Get unread count
		history, err := s.client.GetConversationHistoryContext(historyCtx, &slack.GetConversationHistoryParameters{
			ChannelID: ch.ID,
			Limit:     1,
		})
		historyCancel()

		lastActivity := time.Now()
		if err == nil && len(history.Messages) > 0 {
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

	// Create a timeout context for the main API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Get messages from the channel with a smaller limit to avoid timeouts
	params := &slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Oldest:    oldest,
		Limit:     50, // Reduced from 100
	}

	history, err := s.client.GetConversationHistoryContext(ctxWithTimeout, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation history: %w", err)
	}

	messages := make([]SlackMessage, 0, len(history.Messages))

	// Get channel info once to reuse
	channelInfoCtx, channelInfoCancel := context.WithTimeout(ctx, 5*time.Second)
	channelInfo, channelErr := s.client.GetConversationInfoContext(channelInfoCtx, &slack.GetConversationInfoInput{
		ChannelID: channelID,
	})
	channelInfoCancel()

	channelName := ""
	if channelErr == nil {
		channelName = channelInfo.Name
	}

	// Process a limited number of messages to avoid timeouts
	maxMessagesToProcess := 20
	if len(history.Messages) > maxMessagesToProcess {
		history.Messages = history.Messages[:maxMessagesToProcess]
	}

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

		// Use cached channel name if available
		userNameToUse := "unknown"

		// Add a small delay between user info calls to avoid rate limiting
		time.Sleep(50 * time.Millisecond)

		// Create a separate timeout context for user info call
		userInfoCtx, userInfoCancel := context.WithTimeout(ctx, 3*time.Second)
		// Get user info
		userInfo, err := s.client.GetUserInfoContext(userInfoCtx, msg.User)
		userInfoCancel()

		if err == nil {
			userNameToUse = userInfo.Name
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
			ChannelName: channelName,
			Timestamp:   msg.Timestamp,
			CreatedAt:   createdAt,
			User:        msg.User,
			UserName:    userNameToUse,
			ThreadTS:    msg.ThreadTimestamp,
			HasMention:  hasMention,
			Attachments: attachments,
			Reactions:   reactions,
			IsStarred:   msg.IsStarred,
		})
	}

	return messages, nil
}

// GetUserInfo fetches information about a Slack user
func (s *SlackIntegration) GetUserInfo(ctx context.Context, userID string) (*SlackUser, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Create timeout contexts for API calls
	userInfoCtx, userInfoCancel := context.WithTimeout(ctx, 10*time.Second)
	defer userInfoCancel()

	userInfo, err := s.client.GetUserInfoContext(userInfoCtx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	presenceCtx, presenceCancel := context.WithTimeout(ctx, 5*time.Second)
	defer presenceCancel()

	presence, err := s.client.GetUserPresenceContext(presenceCtx, userID)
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
	channelsCtx, channelsCancel := context.WithTimeout(ctx, 15*time.Second)
	channels, err := s.GetUserChannels(channelsCtx)
	channelsCancel()

	if err != nil {
		return nil, fmt.Errorf("failed to get user channels: %w", err)
	}

	// Limit the number of channels to process
	maxChannels := 5
	if len(channels) > maxChannels {
		channels = channels[:maxChannels]
	}

	var notifications []SlackNotification

	for _, channel := range channels {
		// Add a delay between channel processing
		time.Sleep(100 * time.Millisecond)

		// Create a timeout context for each channel history call
		historyCtx, historyCancel := context.WithTimeout(ctx, 5*time.Second)

		// Look for member_joined_channel events in the conversation history
		params := &slack.GetConversationHistoryParameters{
			ChannelID: channel.ID,
			Oldest:    oldest,
			Limit:     20, // Reduced from 100
		}

		history, err := s.client.GetConversationHistoryContext(historyCtx, params)
		historyCancel()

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

// GetThreadMessages fetches all messages in a thread
func (s *SlackIntegration) GetThreadMessages(ctx context.Context, channelID string, threadTS string) (*SlackThread, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Create timeout contexts for the API calls
	parentCtx, parentCancel := context.WithTimeout(ctx, 10*time.Second)
	defer parentCancel()

	// Get parent message first
	params := &slack.GetConversationHistoryParameters{
		ChannelID: channelID,
		Latest:    threadTS,
		Limit:     1,
		Inclusive: true,
	}

	history, err := s.client.GetConversationHistoryContext(parentCtx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get parent message: %w", err)
	}

	if len(history.Messages) == 0 {
		return nil, errors.New("parent message not found")
	}

	// Create timeout context for replies API call
	repliesCtx, repliesCancel := context.WithTimeout(ctx, 10*time.Second)
	defer repliesCancel()

	// Get thread replies with a smaller limit
	repliesParams := &slack.GetConversationRepliesParameters{
		ChannelID: channelID,
		Timestamp: threadTS,
		Limit:     50, // Reduced from 100
	}

	replies, _, _, err := s.client.GetConversationRepliesContext(repliesCtx, repliesParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get thread replies: %w", err)
	}

	// Convert the parent message
	parentMsg := history.Messages[0]
	createdAt, _ := parseTimestamp(parentMsg.Timestamp)

	// Get channel info once to reuse
	channelInfoCtx, channelInfoCancel := context.WithTimeout(ctx, 5*time.Second)
	channelInfo, _ := s.client.GetConversationInfoContext(channelInfoCtx, &slack.GetConversationInfoInput{
		ChannelID: channelID,
	})
	channelInfoCancel()

	channelName := ""
	if channelInfo != nil {
		channelName = channelInfo.Name
	}

	userInfoCtx, userInfoCancel := context.WithTimeout(ctx, 5*time.Second)
	// Get user info
	userInfo, _ := s.client.GetUserInfoContext(userInfoCtx, parentMsg.User)
	userInfoCancel()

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

	// Limit the number of replies to process
	maxReplies := 20
	if len(replies) > maxReplies+1 { // +1 because first item is the parent
		replies = replies[:maxReplies+1]
	}

	// Convert replies (skip the first one as it's the parent)
	threadReplies := make([]SlackMessage, 0, len(replies)-1)
	if len(replies) > 1 {
		for i := 1; i < len(replies); i++ {
			reply := replies[i]
			replyCreatedAt, _ := parseTimestamp(reply.Timestamp)

			// Add a small delay between user info calls
			time.Sleep(50 * time.Millisecond)

			replyUserInfoCtx, replyUserInfoCancel := context.WithTimeout(ctx, 3*time.Second)
			// Get user info for reply
			replyUserInfo, _ := s.client.GetUserInfoContext(replyUserInfoCtx, reply.User)
			replyUserInfoCancel()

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

	// Limit the number of channels to process
	maxChannels := 10
	if len(channels) > maxChannels {
		channels = channels[:maxChannels]
	}

	var unreadMessages []SlackMessage
	for _, channel := range channels {
		if channel.UnreadCount > 0 {
			// Add a delay between channel processing to avoid rate limiting
			time.Sleep(100 * time.Millisecond)

			// Create a separate timeout context for each channel
			channelCtx, channelCancel := context.WithTimeout(ctx, 8*time.Second)

			// Get recent messages for this channel with a shorter time window
			messages, err := s.GetChannelMessages(channelCtx, channel.ID, time.Now().Add(-3*24*time.Hour))
			channelCancel()

			if err != nil {
				continue
			}

			// Add messages to the unread list
			unreadMessages = append(unreadMessages, messages...)

			// Limit the total number of unread messages to avoid processing too many
			if len(unreadMessages) > 50 {
				break
			}
		}
	}

	return unreadMessages, nil
}

// GetMentions fetches all messages that mention the user
func (s *SlackIntegration) GetMentions(ctx context.Context) ([]SlackMessage, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Get all channels, but use a timeout context
	channelsCtx, channelsCancel := context.WithTimeout(ctx, 20*time.Second)
	channels, err := s.GetUserChannels(channelsCtx)
	channelsCancel()

	if err != nil {
		return nil, fmt.Errorf("failed to get user channels: %w", err)
	}

	// Limit the number of channels to process
	maxChannels := 5
	if len(channels) > maxChannels {
		channels = channels[:maxChannels]
	}

	var mentions []SlackMessage
	for _, channel := range channels {
		// Add a delay between channel processing
		time.Sleep(200 * time.Millisecond)

		// Create a separate timeout context for each channel
		channelCtx, channelCancel := context.WithTimeout(ctx, 5*time.Second)

		// Get recent messages for this channel (with a shorter time window)
		messages, err := s.GetChannelMessages(channelCtx, channel.ID, time.Now().Add(-3*24*time.Hour))
		channelCancel()

		if err != nil {
			continue
		}

		// Filter for messages that mention the user
		for _, msg := range messages {
			if msg.HasMention {
				mentions = append(mentions, msg)
			}
		}

		// Limit the total number of mentions to avoid processing too many
		if len(mentions) > 20 {
			break
		}
	}

	return mentions, nil
}

// SearchMessages searches for messages matching a query
func (s *SlackIntegration) SearchMessages(ctx context.Context, query string) ([]SlackMessage, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the search API call
	searchCtx, searchCancel := context.WithTimeout(ctx, 15*time.Second)
	defer searchCancel()

	// Use the search API to find messages with a smaller count
	searchParams := &slack.SearchParameters{
		Sort:          "timestamp",
		SortDirection: "desc",
		Count:         20, // Reduced from 100
	}

	searchResults, err := s.client.SearchMessagesContext(searchCtx, query, *searchParams)
	if err != nil {
		return nil, fmt.Errorf("failed to search messages: %w", err)
	}

	// Limit the number of matches to process
	maxMatches := 10
	if len(searchResults.Matches) > maxMatches {
		searchResults.Matches = searchResults.Matches[:maxMatches]
	}

	messages := make([]SlackMessage, 0, len(searchResults.Matches))

	// Process each match with individual timeout contexts
	for _, match := range searchResults.Matches {
		createdAt, _ := parseTimestamp(match.Timestamp)

		// Add a small delay between API calls
		time.Sleep(100 * time.Millisecond)

		// Create timeout contexts for channel and user info
		channelInfoCtx, channelInfoCancel := context.WithTimeout(ctx, 5*time.Second)
		// Get channel info
		channelInfo, err := s.client.GetConversationInfoContext(channelInfoCtx, &slack.GetConversationInfoInput{
			ChannelID: match.Channel.ID,
		})
		channelInfoCancel()

		if err != nil {
			continue
		}

		// Add a small delay between API calls
		time.Sleep(100 * time.Millisecond)

		userInfoCtx, userInfoCancel := context.WithTimeout(ctx, 5*time.Second)
		// Get user info
		userInfo, err := s.client.GetUserInfoContext(userInfoCtx, match.User)
		userInfoCancel()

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

// Interface implementations

// GetUsers implements the Integration interface
func (s *SlackIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	if s.dryRun {
		return fakergenerator.GenerateFakeUsers(5), nil
	}
	// Implementation would fetch real Slack users
	return []integrations.GenericUser{}, nil
}

// GetIssues implements the Integration interface
func (s *SlackIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	if s.dryRun {
		return fakergenerator.GenerateFakeIssues(5, "slack"), nil
	}
	// Slack doesn't have issues
	return []integrations.GenericIssue{}, nil
}

// GetPullRequests implements the Integration interface
func (s *SlackIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	if s.dryRun {
		return fakergenerator.GenerateFakePullRequests(3, "slack"), nil
	}
	// Slack doesn't have pull requests
	return []integrations.GenericPullRequest{}, nil
}

// GetWorkItems implements the Integration interface
func (s *SlackIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	if s.dryRun {
		return fakergenerator.GenerateFakeWorkItems(3, "slack"), nil
	}
	// Slack doesn't have work items
	return []integrations.GenericWorkItem{}, nil
}

// GetNotifications implements the Integration interface for generic notifications
func (s *SlackIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	if s.dryRun {
		return fakergenerator.GenerateFakeNotifications(5, "slack"), nil
	}

	// Get Slack-specific notifications and convert them to generic format
	slackNotifs, err := s.getSlackNotifications(ctx)
	if err != nil {
		return nil, err
	}

	// Convert to generic notifications
	result := make([]integrations.GenericNotification, len(slackNotifs))
	for i, notif := range slackNotifs {
		result[i] = integrations.GenericNotification{
			ID:        notif.ID,
			Type:      notif.Type,
			Title:     notif.Channel,
			Content:   notif.Text,
			CreatedAt: notif.CreatedAt.Format(time.RFC3339),
			URL:       notif.Link,
			IsRead:    false, // Slack doesn't track read status in this structure
			Source:    "slack",
		}
	}

	return result, nil
}

// getSlackNotifications is the renamed original GetNotifications
func (s *SlackIntegration) getSlackNotifications(ctx context.Context) ([]SlackNotification, error) {
	return s.GetSlackNotifications(ctx)
}

// GetMessages implements the Integration interface
func (s *SlackIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	if s.dryRun {
		return fakergenerator.GenerateFakeMessages(10, "slack"), nil
	}
	// Implementation would fetch real Slack messages
	return []integrations.GenericMessage{}, nil
}

// GetChannels implements the Integration interface
func (s *SlackIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	if s.dryRun {
		return fakergenerator.GenerateFakeChannels(5, "slack"), nil
	}
	// Implementation would fetch real Slack channels
	return []integrations.GenericChannel{}, nil
}

// GetDefaultSettings returns default settings for Slack integration
func (s *SlackIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "30m", // Slack messages are real-time, so check frequently
		Enabled:        true,
		CustomSettings: make(map[string]interface{}),
	}
}

// GetSettingsSchema returns the schema for Slack-specific settings
func (s *SlackIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
	return integrations.IntegrationSettingsSchema{
		DefaultFetchInterval: "30m",
		FetchIntervalOptions: []integrations.FetchIntervalOption{
			{Value: "5m", Label: "Every 5 minutes"},
			{Value: "15m", Label: "Every 15 minutes"},
			{Value: "30m", Label: "Every 30 minutes"},
			{Value: "1h", Label: "Every hour"},
			{Value: "2h", Label: "Every 2 hours"},
			{Value: "6h", Label: "Every 6 hours"},
		},
		CustomFields: []integrations.IntegrationSettingsField{
			{
				Name:        "includeDirectMessages",
				Label:       "Include Direct Messages",
				Type:        "boolean",
				Required:    false,
				Description: "Include direct messages in data fetching",
				Default:     false,
			},
			{
				Name:        "includePrivateChannels",
				Label:       "Include Private Channels",
				Type:        "boolean",
				Required:    false,
				Description: "Include private channels in data fetching",
				Default:     true,
			},
		},
	}
}

// ValidateSettings validates Slack-specific settings
func (s *SlackIntegration) ValidateSettings(settings map[string]interface{}) error {
	if includeDMs, ok := settings["includeDirectMessages"]; ok {
		if _, isBool := includeDMs.(bool); !isBool {
			return errors.New("includeDirectMessages must be a boolean")
		}
	}

	if includePrivate, ok := settings["includePrivateChannels"]; ok {
		if _, isBool := includePrivate.(bool); !isBool {
			return errors.New("includePrivateChannels must be a boolean")
		}
	}

	return nil
}

// GetActions returns the list of actions supported by Slack integration
func (s *SlackIntegration) GetActions() []integrations.IntegrationAction {
	return []integrations.IntegrationAction{
		{
			ID:          "send_message",
			Name:        "Send Message",
			Description: "Send a message to a Slack channel",
			Category:    "notify",
			EntityTypes: []string{"GenericMessage", "GenericNotification"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "channel",
					Label:       "Channel",
					Type:        "text",
					Required:    true,
					Description: "Channel ID or name (e.g., #general, C1234567890)",
				},
				{
					Name:        "text",
					Label:       "Message Text",
					Type:        "textarea",
					Required:    true,
					Description: "Message content",
				},
			},
		},
		{
			ID:          "post_to_channel",
			Name:        "Post to Channel",
			Description: "Post a formatted message to a Slack channel",
			Category:    "notify",
			EntityTypes: []string{"GenericMessage", "GenericNotification"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "channel",
					Label:       "Channel",
					Type:        "text",
					Required:    true,
					Description: "Channel ID or name",
				},
				{
					Name:        "text",
					Label:       "Message Text",
					Type:        "textarea",
					Required:    true,
					Description: "Message content",
				},
				{
					Name:        "thread_ts",
					Label:       "Thread Timestamp",
					Type:        "text",
					Required:    false,
					Description: "Optional: Reply in thread (timestamp of parent message)",
				},
			},
		},
	}
}

// ExecuteAction executes an action for Slack integration
func (s *SlackIntegration) ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*integrations.ActionResult, error) {
	if err := s.Validate(); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Integration not validated: %v", err),
		}, nil
	}

	if s.dryRun {
		return &integrations.ActionResult{
			Success: true,
			Message: fmt.Sprintf("[DRY RUN] Would execute action '%s'", actionID),
			Data:    map[string]interface{}{"action": actionID, "params": params},
		}, nil
	}

	if s.botClient == nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   "bot client not configured",
		}, nil
	}

	switch actionID {
	case "send_message", "post_to_channel":
		return s.postMessage(ctx, params)
	default:
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown action: %s", actionID),
		}, nil
	}
}

// postMessage posts a message to Slack
func (s *SlackIntegration) postMessage(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	channel, _ := params["channel"].(string)
	text, _ := params["text"].(string)

	if channel == "" || text == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "channel and text are required",
		}, nil
	}

	opts := []slack.MsgOption{slack.MsgOptionText(text, false)}
	if threadTS, ok := params["thread_ts"].(string); ok && threadTS != "" {
		opts = append(opts, slack.MsgOptionTS(threadTS))
	}

	channelID, timestamp, err := s.botClient.PostMessageContext(ctx, channel, opts...)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to post message: %v", err),
		}, nil
	}

	return &integrations.ActionResult{
		Success:  true,
		Message:  "Message posted successfully",
		EntityID: timestamp,
		Data: map[string]interface{}{
			"channel":   channelID,
			"timestamp": timestamp,
		},
	}, nil
}

func init() {
	// Register this integration with the registry
	integrations.RegisterIntegration("slack", &SlackIntegration{})
}
