# Zapier Integration Documentation

## Overview

This document provides comprehensive documentation for the Zapier integration module, which allows for interaction with the Zapier API to manage Zaps (automations), folders, connected apps, and perform various actions within a Zapier workspace.

## Table of Contents

1. [Setup and Configuration](#setup-and-configuration)
2. [API Authentication](#api-authentication)
3. [Integration Methods](#integration-methods)
   - [Initialization](#initialization)
   - [Zap Management](#zap-management)
   - [Folder Management](#folder-management)
   - [Connected Apps](#connected-apps)
   - [Tasks and Executions](#tasks-and-executions)
   - [Webhooks](#webhooks)
   - [Workspaces and Account](#workspaces-and-account)
   - [Monitoring and Stats](#monitoring-and-stats)
4. [Data Structures](#data-structures)
5. [Error Handling](#error-handling)
6. [Best Practices](#best-practices)
7. [Examples](#examples)

## Setup and Configuration

### Installation

No external libraries are required as the integration uses the standard Go HTTP client with proper timeout configurations.

### Required Environment Variables

Set up the following environment variables:

```
ZAPIER_API_KEY="your-zapier-api-key"
ZAPIER_WORKSPACE_ID="your-workspace-id"
```

### Creating a New Integration

```go
// Create a new Zapier integration instance
zapierIntegration := integrations.NewZapierIntegration("My Zapier Integration")

// Initialize with configuration
err := zapierIntegration.Initialize(map[string]interface{}{
    "api_key":      os.Getenv("ZAPIER_API_KEY"),
    "workspace_id": os.Getenv("ZAPIER_WORKSPACE_ID"),
    "base_url":     "https://api.zapier.com/v1", // Optional, defaults to this value
})

if err != nil {
    log.Fatalf("Failed to initialize Zapier integration: %v", err)
}
```

## API Authentication

Zapier uses API key authentication. You can obtain an API key from your Zapier account settings under the Developer section.

The API key should be included in the Authorization header of all requests:

```
Authorization: Bearer your-zapier-api-key
```

## Integration Methods

### Initialization

#### Initialize

Sets up the Zapier integration with the necessary configuration.

```go
err := zapierIntegration.Initialize(config map[string]interface{})
```

Required configuration parameters:
- `api_key` (string): Zapier API key

Optional configuration parameters:
- `base_url` (string): Base URL for the Zapier API (defaults to "https://api.zapier.com/v1")
- `workspace_id` (string): Default workspace ID to use for operations

#### Validate

Checks if the Zapier integration is properly configured.

```go
err := zapierIntegration.Validate()
```

### Zap Management

#### GetZaps

Fetches all Zaps for the user.

```go
zaps, err := zapierIntegration.GetZaps(ctx context.Context)
```

#### GetZapDetails

Fetches details for a specific Zap.

```go
zapDetails, err := zapierIntegration.GetZapDetails(ctx context.Context, zapID string)
```

#### ToggleZap

Turns a Zap on or off.

```go
err := zapierIntegration.ToggleZap(ctx context.Context, zapID string, enable bool)
```

#### CreateZap

Creates a new Zap (simplified version, as Zap creation is complex).

```go
zapID, err := zapierIntegration.CreateZap(ctx context.Context, title string, description string)
```

#### MoveZapToFolder

Moves a Zap to a folder.

```go
err := zapierIntegration.MoveZapToFolder(ctx context.Context, zapID string, folderID string)
```

#### ShareZapWithUser

Shares a Zap with another user.

```go
err := zapierIntegration.ShareZapWithUser(ctx context.Context, zapID string, userEmail string)
```

#### GetSharedZaps

Fetches Zaps that have been shared with the user.

```go
zaps, err := zapierIntegration.GetSharedZaps(ctx context.Context)
```

#### ExportZap

Exports a Zap as a JSON configuration.

```go
exportData, err := zapierIntegration.ExportZap(ctx context.Context, zapID string)
```

#### ImportZap

Imports a Zap from a JSON configuration.

```go
zapID, err := zapierIntegration.ImportZap(ctx context.Context, zapConfig map[string]interface{})
```

#### CloneZap

Creates a copy of an existing Zap.

```go
newZapID, err := zapierIntegration.CloneZap(ctx context.Context, zapID string, newTitle string)
```

#### SearchZaps

Searches for Zaps matching a query.

```go
zaps, err := zapierIntegration.SearchZaps(ctx context.Context, query string, limit int)
```

#### GetZapHistory

Fetches the history of changes for a specific Zap.

```go
history, err := zapierIntegration.GetZapHistory(ctx context.Context, zapID string, limit int)
```

### Folder Management

#### GetFolders

Fetches all folders for the user.

```go
folders, err := zapierIntegration.GetFolders(ctx context.Context)
```

#### CreateFolder

Creates a new folder.

```go
folderID, err := zapierIntegration.CreateFolder(ctx context.Context, name string, parentID string)
```

### Connected Apps

#### GetConnectedApps

Fetches all connected apps for the user.

```go
apps, err := zapierIntegration.GetConnectedApps(ctx context.Context)
```

#### GetAppDetails

Fetches details for a specific app.

```go
appDetails, err := zapierIntegration.GetAppDetails(ctx context.Context, appID string)
```

### Tasks and Executions

#### GetRecentTasks

Fetches recent task executions.

```go
tasks, err := zapierIntegration.GetRecentTasks(ctx context.Context, limit int)
```

#### GetZapTasks

Fetches task executions for a specific Zap.

```go
tasks, err := zapierIntegration.GetZapTasks(ctx context.Context, zapID string, limit int)
```

#### GetTaskDetails

Fetches details for a specific task.

```go
taskDetails, err := zapierIntegration.GetTaskDetails(ctx context.Context, taskID string)
```

#### GetErroredTasks

Fetches tasks that have errored.

```go
tasks, err := zapierIntegration.GetErroredTasks(ctx context.Context, limit int)
```

#### RetryTask

Retries a failed task.

```go
err := zapierIntegration.RetryTask(ctx context.Context, taskID string)
```

#### GetTasksForPeriod

Fetches tasks executed in a specific time period.

```go
tasks, err := zapierIntegration.GetTasksForPeriod(ctx context.Context, startTime, endTime time.Time, limit int)
```

#### TriggerZap

Manually triggers a Zap with data.

```go
taskID, err := zapierIntegration.TriggerZap(ctx context.Context, zapID string, data map[string]interface{})
```

### Webhooks

#### CreateWebhook

Creates a new webhook.

```go
webhook, err := zapierIntegration.CreateWebhook(ctx context.Context, description string)
```

#### GetWebhooks

Fetches all webhooks for the user.

```go
webhooks, err := zapierIntegration.GetWebhooks(ctx context.Context)
```

#### DeleteWebhook

Deletes a webhook.

```go
err := zapierIntegration.DeleteWebhook(ctx context.Context, webhookID string)
```

#### TestWebhook

Sends a test request to a webhook.

```go
err := zapierIntegration.TestWebhook(ctx context.Context, webhookID string, payload map[string]interface{})
```

### Workspaces and Account

#### GetAccountInfo

Fetches information about the user's account.

```go
accountInfo, err := zapierIntegration.GetAccountInfo(ctx context.Context)
```

#### GetWorkspaces

Fetches all workspaces for the user.

```go
workspaces, err := zapierIntegration.GetWorkspaces(ctx context.Context)
```

#### GetWorkspaceMembers

Fetches members of a specific workspace.

```go
memberIDs, err := zapierIntegration.GetWorkspaceMembers(ctx context.Context, workspaceID string)
```

### Monitoring and Stats

#### GetNotifications

Fetches recent notifications.

```go
notifications, err := zapierIntegration.GetNotifications(ctx context.Context, limit int)
```

#### MarkNotificationAsRead

Marks a notification as read.

```go
err := zapierIntegration.MarkNotificationAsRead(ctx context.Context, notificationID string)
```

#### GetTasksMetrics

Fetches metrics about task executions.

```go
metrics, err := zapierIntegration.GetTasksMetrics(ctx context.Context, period string)
```

#### GetZapMetrics

Fetches metrics about a specific Zap.

```go
metrics, err := zapierIntegration.GetZapMetrics(ctx context.Context, zapID string, period string)
```

#### GetTaskStats

Gets statistics about task executions.

```go
stats, err := zapierIntegration.GetTaskStats(ctx context.Context)
```

## Data Structures

### ZapierIntegration

```go
type ZapierIntegration struct {
    Name        string
    APIKey      string
    BaseURL     string
    WorkspaceID string
    client      *http.Client
    initialized bool
}
```

### ZapierZap

```go
type ZapierZap struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Status      string    `json:"status"` // on, off, draft
    CreatedAt   time.Time `json:"createdAt"`
    UpdatedAt   time.Time `json:"updatedAt"`
    AppIDs      []string  `json:"appIds"`
    FolderID    string    `json:"folderId,omitempty"`
    IsShared    bool      `json:"isShared"`
    OwnerID     string    `json:"ownerId"`
}
```

### ZapierFolder

```go
type ZapierFolder struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    ParentID  string    `json:"parentId,omitempty"`
    CreatedAt time.Time `json:"createdAt"`
    UpdatedAt time.Time `json:"updatedAt"`
    ZapCount  int       `json:"zapCount"`
}
```

### ZapierApp

```go
type ZapierApp struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Slug        string    `json:"slug"`
    Description string    `json:"description"`
    LogoURL     string    `json:"logoUrl"`
    ConnectedAt time.Time `json:"connectedAt"`
    Status      string    `json:"status"` // connected, disconnected
}
```

### ZapierAccount

```go
type ZapierAccount struct {
    ID             string    `json:"id"`
    Email          string    `json:"email"`
    Name           string    `json:"name"`
    CreatedAt      time.Time `json:"createdAt"`
    Plan           string    `json:"plan"`
    ZapCount       int       `json:"zapCount"`
    ConnectedApps  int       `json:"connectedApps"`
    TasksThisMonth int       `json:"tasksThisMonth"`
    TaskLimit      int       `json:"taskLimit"`
}
```

### ZapierWorkspace

```go
type ZapierWorkspace struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    CreatedAt time.Time `json:"createdAt"`
    OwnerID   string    `json:"ownerId"`
    MemberIDs []string  `json:"memberIds"`
}
```

### ZapierTask

```go
type ZapierTask struct {
    ID            string          `json:"id"`
    ZapID         string          `json:"zapId"`
    ZapTitle      string          `json:"zapTitle"`
    Status        string          `json:"status"` // success, error, pending
    ExecutedAt    time.Time       `json:"executedAt"`
    TriggerApp    string          `json:"triggerApp"`
    ActionApps    []string        `json:"actionApps"`
    Duration      int             `json:"duration"` // in milliseconds
    ErrorMessage  string          `json:"errorMessage,omitempty"`
    InputData     json.RawMessage `json:"inputData,omitempty"`
    OutputData    json.RawMessage `json:"outputData,omitempty"`
    AttemptNumber int             `json:"attemptNumber"`
    MaxAttempts   int             `json:"maxAttempts"`
}
```

### ZapierNotification

```go
type ZapierNotification struct {
    ID        string    `json:"id"`
    Type      string    `json:"type"` // zap_success, zap_error, task_limit_warning, etc.
    ZapID     string    `json:"zapId,omitempty"`
    ZapTitle  string    `json:"zapTitle,omitempty"`
    Message   string    `json:"message"`
    CreatedAt time.Time `json:"createdAt"`
    IsRead    bool      `json:"isRead"`
    Link      string    `json:"link,omitempty"`
}
```

### ZapierWebhook

```go
type ZapierWebhook struct {
    ID          string    `json:"id"`
    URL         string    `json:"url"`
    Description string    `json:"description"`
    CreatedAt   time.Time `json:"createdAt"`
    ZapID       string    `json:"zapId,omitempty"`
    SecretKey   string    `json:"secretKey,omitempty"`
    IsActive    bool      `json:"isActive"`
}
```

## Error Handling

The integration uses standard Go error handling patterns. Most methods return an error as their last return value, which should be checked after each call.

Common errors:
- `integration not initialized`: Call Initialize before using other methods
- `zapier API key is required`: The API key is missing or empty
- `failed to get zaps`: Issue with retrieving Zaps
- `failed to execute request`: Network or API communication issue
- `API error (status 400)`: The API returned an error response

## Best Practices

1. **API Key Security**
   - Never hardcode API keys in your application
   - Use environment variables or a secure secret manager
   - Consider rotating API keys periodically

2. **Error Handling**
   - Always check error returns from methods
   - Implement retry logic for transient errors
   - Log informative error messages

3. **Rate Limiting**
   - Be aware of Zapier API rate limits
   - Implement backoff strategies for high-volume requests
   - Monitor task usage to avoid exceeding plan limits

4. **Context Usage**
   - Always pass a context.Context to methods
   - Use timeouts to prevent indefinite waits
   - Consider cancellation for long-running operations

5. **Performance**
   - Cache frequently accessed data when appropriate
   - Use pagination and limit parameters for large data sets
   - Batch operations when possible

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
    // Create a new Zapier integration
    zapierIntegration := integrations.NewZapierIntegration("My Zapier App")

    // Initialize with configuration
    err := zapierIntegration.Initialize(map[string]interface{}{
        "api_key":      os.Getenv("ZAPIER_API_KEY"),
        "workspace_id": os.Getenv("ZAPIER_WORKSPACE_ID"),
    })

    if err != nil {
        log.Fatalf("Failed to initialize Zapier integration: %v", err)
    }

    // Validate the integration
    if err := zapierIntegration.Validate(); err != nil {
        log.Fatalf("Integration validation failed: %v", err)
    }

    log.Println("Zapier integration initialized successfully")
}
```

### Managing Zaps

```go
// Get all Zaps
ctx := context.Background()
zaps, err := zapierIntegration.GetZaps(ctx)
if err != nil {
    log.Fatalf("Failed to get zaps: %v", err)
}

log.Printf("Retrieved %d zaps", len(zaps))

// Create a new Zap
title := "My Test Zap"
description := "A Zap created using the integration"
zapID, err := zapierIntegration.CreateZap(ctx, title, description)
if err != nil {
    log.Fatalf("Failed to create zap: %v", err)
}

log.Printf("Created new zap with ID: %s", zapID)

// Toggle a Zap on
err = zapierIntegration.ToggleZap(ctx, zapID, true)
if err != nil {
    log.Fatalf("Failed to toggle zap on: %v", err)
}

log.Printf("Zap %s has been turned on", zapID)

// Get details about a specific Zap
zapDetails, err := zapierIntegration.GetZapDetails(ctx, zapID)
if err != nil {
    log.Fatalf("Failed to get zap details: %v", err)
}

log.Printf("Zap '%s' status: %s", zapDetails.Title, zapDetails.Status)
```

### Working with Folders

```go
// Get all folders
ctx := context.Background()
folders, err := zapierIntegration.GetFolders(ctx)
if err != nil {
    log.Fatalf("Failed to get folders: %v", err)
}

log.Printf("Retrieved %d folders", len(folders))

// Create a new folder
folderName := "My Projects"
parentID := "" // Root level folder
folderID, err := zapierIntegration.CreateFolder(ctx, folderName, parentID)
if err != nil {
    log.Fatalf("Failed to create folder: %v", err)
}

log.Printf("Created new folder with ID: %s", folderID)

// Move a Zap to a folder
zapID := "abc123"
err = zapierIntegration.MoveZapToFolder(ctx, zapID, folderID)
if err != nil {
    log.Fatalf("Failed to move zap to folder: %v", err)
}

log.Printf("Moved zap %s to folder %s", zapID, folderID)
```

### Handling Tasks and Executions

```go
// Get recent tasks
ctx := context.Background()
limit := 10
tasks, err := zapierIntegration.GetRecentTasks(ctx, limit)
if err != nil {
    log.Fatalf("Failed to get recent tasks: %v", err)
}

log.Printf("Retrieved %d recent tasks", len(tasks))

// Get tasks for a specific Zap
zapID := "abc123"
zapTasks, err := zapierIntegration.GetZapTasks(ctx, zapID, limit)
if err != nil {
    log.Fatalf("Failed to get zap tasks: %v", err)
}

log.Printf("Zap has %d recent task executions", len(zapTasks))

// Get errored tasks
erroredTasks, err := zapierIntegration.GetErroredTasks(ctx, limit)
if err != nil {
    log.Fatalf("Failed to get errored tasks: %v", err)
}

log.Printf("Found %d errored tasks", len(erroredTasks))

// Retry a failed task
if len(erroredTasks) > 0 {
    taskID := erroredTasks[0].ID
    err = zapierIntegration.RetryTask(ctx, taskID)
    if err != nil {
        log.Fatalf("Failed to retry task: %v", err)
    }

    log.Printf("Retried task %s", taskID)
}

// Trigger a Zap manually
zapID = "abc123"
data := map[string]interface{}{
    "email": "user@example.com",
    "name":  "John Doe",
}

taskID, err := zapierIntegration.TriggerZap(ctx, zapID, data)
if err != nil {
    log.Fatalf("Failed to trigger zap: %v", err)
}

log.Printf("Triggered zap %s, task ID: %s", zapID, taskID)
```

### Managing Webhooks

```go
// Create a new webhook
ctx := context.Background()
description := "My test webhook"
webhook, err := zapierIntegration.CreateWebhook(ctx, description)
if err != nil {
    log.Fatalf("Failed to create webhook: %v", err)
}

log.Printf("Created webhook with ID %s and URL %s", webhook.ID, webhook.URL)

// Get all webhooks
webhooks, err := zapierIntegration.GetWebhooks(ctx)
if err != nil {
    log.Fatalf("Failed to get webhooks: %v", err)
}

log.Printf("Retrieved %d webhooks", len(webhooks))

// Test a webhook
webhookID := webhook.ID
payload := map[string]interface{}{
    "message": "This is a test",
    "time":    time.Now().String(),
}

err = zapierIntegration.TestWebhook(ctx, webhookID, payload)
if err != nil {
    log.Fatalf("Failed to test webhook: %v", err)
}

log.Printf("Successfully tested webhook %s", webhookID)

// Delete a webhook
err = zapierIntegration.DeleteWebhook(ctx, webhookID)
if err != nil {
    log.Fatalf("Failed to delete webhook: %v", err)
}

log.Printf("Deleted webhook %s", webhookID)
```

### Account and Workspaces

```go
// Get account information
ctx := context.Background()
accountInfo, err := zapierIntegration.GetAccountInfo(ctx)
if err != nil {
    log.Fatalf("Failed to get account info: %v", err)
}

log.Printf("Account: %s (%s)", accountInfo.Name, accountInfo.Email)
log.Printf("Plan: %s, Tasks used this month: %d/%d", accountInfo.Plan, accountInfo.TasksThisMonth, accountInfo.TaskLimit)

// Get workspaces
workspaces, err := zapierIntegration.GetWorkspaces(ctx)
if err != nil {
    log.Fatalf("Failed to get workspaces: %v", err)
}

log.Printf("User has %d workspaces", len(workspaces))

// Get workspace members
if len(workspaces) > 0 {
    workspaceID := workspaces[0].ID
    members, err := zapierIntegration.GetWorkspaceMembers(ctx, workspaceID)
    if err != nil {
        log.Fatalf("Failed to get workspace members: %v", err)
    }

    log.Printf("Workspace has %d members", len(members))
}

// Get connected apps
apps, err := zapierIntegration.GetConnectedApps(ctx)
if err != nil {
    log.Fatalf("Failed to get connected apps: %v", err)
}

log.Printf("Account has %d connected apps", len(apps))
```

### Monitoring and Statistics

```go
// Get metrics about task executions
ctx := context.Background()
period := "month"
metrics, err := zapierIntegration.GetTasksMetrics(ctx, period)
if err != nil {
    log.Fatalf("Failed to get tasks metrics: %v", err)
}

log.Printf("Task metrics for the %s: %+v", period, metrics)

// Get Zap-specific metrics
zapID := "abc123"
zapMetrics, err := zapierIntegration.GetZapMetrics(ctx, zapID, period)
if err != nil {
    log.Fatalf("Failed to get zap metrics: %v", err)
}

log.Printf("Zap metrics for the %s: %+v", period, zapMetrics)

// Get task statistics
stats, err := zapierIntegration.GetTaskStats(ctx)
if err != nil {
    log.Fatalf("Failed to get task stats: %v", err)
}

log.Printf("Task statistics: %+v", stats)

// Get notifications
limit := 10
notifications, err := zapierIntegration.GetNotifications(ctx, limit)
if err != nil {
    log.Fatalf("Failed to get notifications: %v", err)
}

log.Printf("Retrieved %d notifications", len(notifications))

// Mark a notification as read
if len(notifications) > 0 {
    notificationID := notifications[0].ID
    err = zapierIntegration.MarkNotificationAsRead(ctx, notificationID)
    if err != nil {
        log.Fatalf("Failed to mark notification as read: %v", err)
    }

    log.Printf("Marked notification %s as read", notificationID)
}
```