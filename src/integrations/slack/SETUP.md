# Slack Integration Documentation

## Overview

This document provides comprehensive documentation for the Slack integration module, which allows for interaction with the Slack API to retrieve messages, channels, user information, and perform various actions within a Slack workspace.

## Table of Contents

1. [Setup and Configuration](#setup-and-configuration)
2. [Required OAuth Scopes](#required-oauth-scopes)
3. [Integration Methods](#integration-methods)
   - [Initialization](#initialization)
   - [Messages and Threads](#messages-and-threads)
   - [Channels](#channels)
   - [Users](#users)
   - [Notifications](#notifications)
   - [Search](#search)
   - [Actions](#actions)
4. [Data Structures](#data-structures)
5. [Error Handling](#error-handling)
6. [Best Practices](#best-practices)
7. [Examples](#examples)

## Setup and Configuration

### Installation

The Slack integration requires the [slack-go/slack](https://github.com/slack-go/slack) library:

```go
go get -u github.com/slack-go/slack
```

### Required Environment Variables

Set up the following environment variables:

```
SLACK_TOKEN="xoxp-your-slack-user-token"
SLACK_BOT_TOKEN="xoxb-your-slack-bot-token"
SLACK_USER_ID="U01ABCD1234"
SLACK_CHANNEL="C01ABCD5678"
```

### Creating a New Integration

```go
// Create a new Slack integration instance
slackIntegration := integrations.NewSlackIntegration("My Slack Integration")

// Initialize with configuration
err := slackIntegration.Initialize(map[string]interface{}{
    "token":      os.Getenv("SLACK_TOKEN"),
    "bot_token":  os.Getenv("SLACK_BOT_TOKEN"),
    "user_id":    os.Getenv("SLACK_USER_ID"),
    "workspaces": []string{"your-workspace-id"},
    "channels":   []string{os.Getenv("SLACK_CHANNEL")},
})

if err != nil {
    log.Fatalf("Failed to initialize Slack integration: %v", err)
}
```

## Required OAuth Scopes

### User Token Scopes (xoxp-)

- `channels:history` - Read messages and history in channels
- `channels:read` - View channel information
- `chat:write` - Send messages
- `files:read` - Access files
- `files:write` - Upload files
- `groups:history` - Read messages in private channels
- `groups:read` - View private channel information
- `im:history` - Read direct message history
- `im:read` - View direct message information
- `mpim:history` - Read group direct message history
- `mpim:read` - View group direct message information
- `reactions:read` - View message reactions
- `reactions:write` - Add reactions to messages
- `search:read` - Search messages
- `stars:read` - View starred items
- `users:read` - View user information
- `users:read.email` - Access user email addresses
- `conversations:write` - Create channels and invite users

### Bot Token Scopes (xoxb-)

- `channels:history`
- `channels:read`
- `chat:write`
- `files:write`
- `groups:history`
- `groups:read`
- `im:history`
- `im:read`
- `mpim:history`
- `mpim:read`
- `reactions:write`
- `users:read`
- `conversations:write`

## Integration Methods

### Initialization

#### Initialize

Sets up the Slack integration with the necessary configuration.

```go
err := slackIntegration.Initialize(config map[string]interface{})
```

Required configuration parameters:
- `token` (string): User OAuth token
- `user_id` (string): Slack user ID

Optional configuration parameters:
- `bot_token` (string): Bot OAuth token
- `workspaces` ([]string): List of workspace IDs
- `channels` ([]string): List of channel IDs

#### Validate

Checks if the Slack integration is properly configured.

```go
err := slackIntegration.Validate()
```

### Messages and Threads

#### GetChannelMessages

Fetches messages from a specific channel.

```go
messages, err := slackIntegration.GetChannelMessages(ctx context.Context, channelID string, since time.Time)
```

#### GetThreadMessages

Fetches all messages in a thread.

```go
thread, err := slackIntegration.GetThreadMessages(ctx context.Context, channelID string, threadTS string)
```

#### GetUnreadMessages

Fetches all unread messages for the user.

```go
messages, err := slackIntegration.GetUnreadMessages(ctx context.Context)
```

#### GetMentions

Fetches all messages that mention the user.

```go
mentions, err := slackIntegration.GetMentions(ctx context.Context)
```

#### GetContextInChat

Fetches context (surrounding messages) for a specific message.

```go
contextMessages, err := slackIntegration.GetContextInChat(ctx context.Context, channelID string, messageTS string, contextSize int)
```

#### SendMessage

Sends a message to a Slack channel.

```go
timestamp, err := slackIntegration.SendMessage(ctx context.Context, channelID string, text string)
```

#### SendThreadReply

Sends a reply to a thread in a Slack channel.

```go
timestamp, err := slackIntegration.SendThreadReply(ctx context.Context, channelID string, threadTS string, text string)
```

#### MarkMessageRead

Marks a message as read.

```go
err := slackIntegration.MarkMessageRead(ctx context.Context, channelID string, timestamp string)
```

### Channels

#### GetUserChannels

Fetches all channels where the user is a member.

```go
channels, err := slackIntegration.GetUserChannels(ctx context.Context)
```

#### GetWorkspaceChannels

Gets a list of all public channels in the workspace.

```go
channels, err := slackIntegration.GetWorkspaceChannels(ctx context.Context)
```

#### JoinChannel

Joins a channel.

```go
err := slackIntegration.JoinChannel(ctx context.Context, channelID string)
```

#### LeaveChannel

Leaves a channel.

```go
err := slackIntegration.LeaveChannel(ctx context.Context, channelID string)
```

#### CreateChannel

Creates a new channel.

```go
channelID, err := slackIntegration.CreateChannel(ctx context.Context, name string, isPrivate bool)
```

#### InviteToChannel

Invites a user to a channel.

```go
err := slackIntegration.InviteToChannel(ctx context.Context, channelID string, userID string)
```

### Users

#### GetUserInfo

Fetches information about a Slack user.

```go
userInfo, err := slackIntegration.GetUserInfo(ctx context.Context, userID string)
```

#### GetWorkspaceUsers

Gets a list of all users in the workspace.

```go
users, err := slackIntegration.GetWorkspaceUsers(ctx context.Context)
```

#### GetUserStatus

Fetches a user's status.

```go
statusText, presence, err := slackIntegration.GetUserStatus(ctx context.Context, userID string)
```

### Notifications

#### GetNotifications

Fetches recent notifications for the user.

```go
notifications, err := slackIntegration.GetNotifications(ctx context.Context)
```

#### GetGroupAdditions

Fetches information about recent group/channel additions.

```go
additions, err := slackIntegration.GetGroupAdditions(ctx context.Context, since time.Time)
```

### Search

#### SearchMessages

Searches for messages matching a query.

```go
results, err := slackIntegration.SearchMessages(ctx context.Context, query string)
```

#### GetStarredItems

Fetches starred items for the user.

```go
starredItems, err := slackIntegration.GetStarredItems(ctx context.Context)
```

### Actions

#### UploadFile

Uploads a file to a Slack channel.

```go
fileID, err := slackIntegration.UploadFile(ctx context.Context, channelID string, filePath string, title string)
```

#### AddReaction

Adds a reaction to a message.

```go
err := slackIntegration.AddReaction(ctx context.Context, channelID string, timestamp string, emoji string)
```

#### WatchForMessages

Starts a real-time messaging session to watch for new messages.

```go
err := slackIntegration.WatchForMessages(ctx context.Context, callbackFunc func(SlackMessage))
```

## Data Structures

### SlackIntegration

```go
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
```

### SlackMessage

```go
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
```

### SlackAttachment

```go
type SlackAttachment struct {
    ID       string `json:"id"`
    Title    string `json:"title"`
    Text     string `json:"text"`
    ImageURL string `json:"imageUrl,omitempty"`
    FileURL  string `json:"fileUrl,omitempty"`
}
```

### SlackReaction

```go
type SlackReaction struct {
    Name  string   `json:"name"`
    Count int      `json:"count"`
    Users []string `json:"users"`
}
```

### SlackThread

```go
type SlackThread struct {
    ParentMessage SlackMessage   `json:"parentMessage"`
    Replies       []SlackMessage `json:"replies"`
    ReplyCount    int            `json:"replyCount"`
    UnreadCount   int            `json:"unreadCount"`
}
```

### SlackChannel

```go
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
```

### SlackUser

```go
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
```

### SlackNotification

```go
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
```

## Error Handling

The integration uses standard Go error handling patterns. Most methods return an error as their last return value, which should be checked after each call.

Common errors:
- `integration not initialized`: Call Initialize before using other methods
- `slack token is required`: The token is missing or empty
- `slack user ID is required`: The user ID is missing or empty
- `failed to get user channels`: Issue with channel retrieval
- `failed to get conversation history`: Issue with message retrieval

## Best Practices

1. **Token Security**
   - Never hardcode tokens in your application
   - Use environment variables or a secure secret manager
   - Consider rotating tokens periodically

2. **Error Handling**
   - Always check error returns from methods
   - Implement retry logic for transient errors
   - Log informative error messages

3. **Rate Limiting**
   - Be aware of Slack API rate limits
   - Implement backoff strategies for high-volume requests
   - Consider using a rate limiting library

4. **Context Usage**
   - Always pass a context.Context to methods
   - Use timeouts to prevent indefinite waits
   - Consider cancellation for long-running operations

5. **Permissions**
   - Use the principle of least privilege when requesting scopes
   - Prefer bot tokens over user tokens when possible
   - Document required scopes for your implementation

## Examples

### Initializing the Integration

```go
package main

import (
    "context"
    "log"
    "os"
    "time"

    "github.com/your-org/your-repo/integrations"
)

func main() {
    // Create a new Slack integration
    slackIntegration := integrations.NewSlackIntegration("My Slack App")

    // Initialize with configuration
    err := slackIntegration.Initialize(map[string]interface{}{
        "token":      os.Getenv("SLACK_TOKEN"),
        "bot_token":  os.Getenv("SLACK_BOT_TOKEN"),
        "user_id":    os.Getenv("SLACK_USER_ID"),
        "workspaces": []string{"your-workspace-id"},
        "channels":   []string{os.Getenv("SLACK_CHANNEL")},
    })

    if err != nil {
        log.Fatalf("Failed to initialize Slack integration: %v", err)
    }

    // Validate the integration
    if err := slackIntegration.Validate(); err != nil {
        log.Fatalf("Integration validation failed: %v", err)
    }

    log.Println("Slack integration initialized successfully")
}
```

### Retrieving and Sending Messages

```go
// Get messages from a channel
ctx := context.Background()
channelID := os.Getenv("SLACK_CHANNEL")
since := time.Now().Add(-24 * time.Hour) // Get messages from the last 24 hours

messages, err := slackIntegration.GetChannelMessages(ctx, channelID, since)
if err != nil {
    log.Fatalf("Failed to get channel messages: %v", err)
}

log.Printf("Retrieved %d messages", len(messages))

// Send a message to the channel
text := "Hello from the Slack integration!"
timestamp, err := slackIntegration.SendMessage(ctx, channelID, text)
if err != nil {
    log.Fatalf("Failed to send message: %v", err)
}

log.Printf("Message sent with timestamp: %s", timestamp)

// Reply to a thread
threadTS := timestamp
replyText := "This is a thread reply!"
replyTimestamp, err := slackIntegration.SendThreadReply(ctx, channelID, threadTS, replyText)
if err != nil {
    log.Fatalf("Failed to send thread reply: %v", err)
}

log.Printf("Thread reply sent with timestamp: %s", replyTimestamp)
```

### Working with Channels

```go
// Get all channels where the user is a member
ctx := context.Background()
channels, err := slackIntegration.GetUserChannels(ctx)
if err != nil {
    log.Fatalf("Failed to get user channels: %v", err)
}

log.Printf("User is a member of %d channels", len(channels))

// Create a new channel
channelName := "new-project-discussion"
isPrivate := true
newChannelID, err := slackIntegration.CreateChannel(ctx, channelName, isPrivate)
if err != nil {
    log.Fatalf("Failed to create channel: %v", err)
}

log.Printf("Created new channel with ID: %s", newChannelID)

// Invite a user to the channel
userID := "U01ABCD5678"
err = slackIntegration.InviteToChannel(ctx, newChannelID, userID)
if err != nil {
    log.Fatalf("Failed to invite user to channel: %v", err)
}

log.Printf("Invited user %s to channel %s", userID, newChannelID)
```

### Handling User Information

```go
// Get information about a user
ctx := context.Background()
userID := "U01ABCD5678"
userInfo, err := slackIntegration.GetUserInfo(ctx, userID)
if err != nil {
    log.Fatalf("Failed to get user info: %v", err)
}

log.Printf("User %s (%s) has email %s", userInfo.Name, userInfo.RealName, userInfo.Email)

// Get user status
statusText, presence, err := slackIntegration.GetUserStatus(ctx, userID)
if err != nil {
    log.Fatalf("Failed to get user status: %v", err)
}

log.Printf("User status: %s, Presence: %s", statusText, presence)

// Get all users in the workspace
users, err := slackIntegration.GetWorkspaceUsers(ctx)
if err != nil {
    log.Fatalf("Failed to get workspace users: %v", err)
}

log.Printf("Workspace has %d users", len(users))
```

### Searching and Notifications

```go
// Search for messages
ctx := context.Background()
query := "important project"
results, err := slackIntegration.SearchMessages(ctx, query)
if err != nil {
    log.Fatalf("Failed to search messages: %v", err)
}

log.Printf("Found %d messages matching query", len(results))

// Get user notifications
notifications, err := slackIntegration.GetNotifications(ctx)
if err != nil {
    log.Fatalf("Failed to get notifications: %v", err)
}

log.Printf("User has %d notifications", len(notifications))

// Get starred items
starredItems, err := slackIntegration.GetStarredItems(ctx)
if err != nil {
    log.Fatalf("Failed to get starred items: %v", err)
}

log.Printf("User has %d starred items", len(starredItems))
```