package zappier

import (
	"caravela-ai/src/integrations"
	"encoding/json"
	"strconv"
	"time"
)

// ToGenericUser converts a Zapier account to a generic user
func (z *ZapierIntegration) ToGenericUser(account ZapierAccount) *integrations.GenericUser {
	return &integrations.GenericUser{
		ID:          account.ID,
		Username:    account.Email,
		Email:       account.Email,
		DisplayName: account.Name,
		Metadata: map[string]string{
			"source":           "zapier",
			"plan":             account.Plan,
			"zap_count":        strconv.Itoa(account.ZapCount),
			"connected_apps":   strconv.Itoa(account.ConnectedApps),
			"tasks_this_month": strconv.Itoa(account.TasksThisMonth),
			"task_limit":       strconv.Itoa(account.TaskLimit),
		},
	}
}

// ToGenericWorkItem converts a Zapier task to a generic work item
func (z *ZapierIntegration) ToGenericWorkItem(task ZapierTask) integrations.GenericWorkItem {
	return integrations.GenericWorkItem{
		ID:          task.ID,
		Type:        "zap",
		Title:       task.ZapTitle,
		Description: task.ZapTitle,
		Status:      task.Status,
		CreatedAt:   task.ExecutedAt.Format(time.RFC3339),
		UpdatedAt:   task.ExecutedAt.Format(time.RFC3339),
		Source:      "zapier",
		Metadata:    map[string]string{},
	}
}

// ToGenericChannel converts a Zapier folder to a generic channel
func (z *ZapierIntegration) ToGenericChannel(folder ZapierFolder) integrations.GenericChannel {
	return integrations.GenericChannel{
		ID:        folder.ID,
		Name:      folder.Name,
		CreatedAt: folder.CreatedAt.Format(time.RFC3339),
		UpdatedAt: folder.UpdatedAt.Format(time.RFC3339),
		Source:    "zapier",
		Metadata: map[string]string{
			"parent_id": folder.ParentID,
			"zap_count": strconv.Itoa(folder.ZapCount),
		},
	}
}

// ToGenericNotification converts a Zapier notification to a generic notification
func (z *ZapierIntegration) ToGenericNotification(notif ZapierNotification) integrations.GenericNotification {
	return integrations.GenericNotification{
		ID:        notif.ID,
		Title:     notif.ZapTitle,
		Content:   notif.Message,
		Type:      "zapier_notification",
		CreatedAt: notif.CreatedAt.Format(time.RFC3339),
		URL:       notif.Link,
		IsRead:    notif.IsRead,
		Source:    "zapier",
		Metadata: map[string]string{
			"zap_id":    notif.ZapID,
			"zap_title": notif.ZapTitle,
		},
	}
}

// ToGenericMessage converts a Zapier task to a generic message
func (z *ZapierIntegration) ToGenericMessage(task ZapierTask) integrations.GenericMessage {
	var inputData, outputData map[string]interface{}
	if task.InputData != nil {
		_ = json.Unmarshal(task.InputData, &inputData)
	}
	if task.OutputData != nil {
		_ = json.Unmarshal(task.OutputData, &outputData)
	}

	content := "Task execution"
	if task.Status == "error" {
		content = "Task error: " + task.ErrorMessage
	}

	return integrations.GenericMessage{
		ID:        task.ID,
		Content:   content,
		CreatedAt: task.ExecutedAt.Format(time.RFC3339),
		Source:    "zapier",
		Type:      "task",
		Metadata: map[string]string{
			"source":       "zapier",
			"zap_id":       task.ZapID,
			"zap_title":    task.ZapTitle,
			"status":       task.Status,
			"trigger_app":  task.TriggerApp,
			"duration_ms":  strconv.Itoa(task.Duration),
			"attempt":      strconv.Itoa(task.AttemptNumber),
			"max_attempts": strconv.Itoa(task.MaxAttempts),
		},
	}
}
