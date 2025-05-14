package integrations

import (
	"encoding/json"
	"time"
)

// ToGenericUser converts a Zapier account to a generic user
func (z *ZapierIntegration) ToGenericUser(account ZapierAccount) *GenericUser {
	return &GenericUser{
		ID:       account.ID,
		Username: account.Email,
		Email:    account.Email,
		DisplayName: account.Name,
		Source:   "zapier",
		Metadata: map[string]string{
			"plan":            account.Plan,
			"zap_count":       string(account.ZapCount),
			"connected_apps":  string(account.ConnectedApps),
			"tasks_this_month": string(account.TasksThisMonth),
			"task_limit":      string(account.TaskLimit),
		},
	}
}

// ToGenericWorkItem converts a Zapier Zap to a generic work item
func (z *ZapierIntegration) ToGenericWorkItem(zap ZapierZap) GenericWorkItem {
	return GenericWorkItem{
		ID:          zap.ID,
		Type:        "zap",
		Title:       zap.Title,
		Description: zap.Description,
		Status:      zap.Status,
		CreatedAt:   zap.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   zap.UpdatedAt.Format(time.RFC3339),
		Author:      &GenericUser{ID: zap.OwnerID, Username: zap.OwnerID},
		Source:      "zapier",
		Metadata: map[string]string{
			"folder_id":  zap.FolderID,
			"is_shared":  string(zap.IsShared),
			"owner_id":   zap.OwnerID,
			"app_count":  string(len(zap.AppIDs)),
		},
	}
}

// ToGenericChannel converts a Zapier folder to a generic channel
func (z *ZapierIntegration) ToGenericChannel(folder ZapierFolder) GenericChannel {
	return GenericChannel{
		ID:          folder.ID,
		Name:        folder.Name,
		CreatedAt:   folder.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   folder.UpdatedAt.Format(time.RFC3339),
		Source:      "zapier",
		Metadata: map[string]string{
			"parent_id": folder.ParentID,
			"zap_count": string(folder.ZapCount),
		},
	}
}

// ToGenericNotification converts a Zapier notification to a generic notification
func (z *ZapierIntegration) ToGenericNotification(notif ZapierNotification) GenericNotification {
	return GenericNotification{
		ID:        notif.ID,
		Type:      notif.Type,
		Title:     notif.ZapTitle,
		Content:   notif.Message,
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
func (z *ZapierIntegration) ToGenericMessage(task ZapierTask) GenericMessage {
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

	return GenericMessage{
		ID:        task.ID,
		Content:   content,
		CreatedAt: task.ExecutedAt.Format(time.RFC3339),
		Metadata: map[string]string{
			"source":         "zapier",
			"zap_id":        task.ZapID,
			"zap_title":     task.ZapTitle,
			"status":        task.Status,
			"trigger_app":   task.TriggerApp,
			"duration_ms":   string(task.Duration),
			"attempt":       string(task.AttemptNumber),
			"max_attempts": string(task.MaxAttempts),
		},
	}
} 