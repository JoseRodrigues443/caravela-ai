package n8n

import (
	"fmt"
	"strconv"

	"caravela-ai/src/integrations"
)

func workflowDisplayName(names map[string]string, workflowID string) string {
	if workflowID == "" {
		return ""
	}
	if n := names[workflowID]; n != "" {
		return n
	}
	return workflowID
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// ToGenericWorkItem maps an n8n execution row to a generic work item.
func ToGenericWorkItem(ex n8nExecutionRow, wfName string) integrations.GenericWorkItem {
	desc := fmt.Sprintf("Execution %s — mode %s", ex.Status, ex.Mode)
	started := ex.StartedAt
	if started == "" {
		started = ex.StoppedAt
	}
	return integrations.GenericWorkItem{
		ID:          ex.ID,
		Type:        "workflow_execution",
		Title:       wfName,
		Description: desc,
		Status:      ex.Status,
		CreatedAt:   started,
		UpdatedAt:   ex.StoppedAt,
		Source:      "n8n",
		Metadata: map[string]string{
			"source":      "n8n",
			"workflow_id": ex.WorkflowID,
			"mode":        ex.Mode,
			"finished":    strconv.FormatBool(ex.Finished),
		},
	}
}

// ToGenericNotificationError maps a failed execution to a generic notification.
func ToGenericNotificationError(ex n8nExecutionRow, wfName string) integrations.GenericNotification {
	return integrations.GenericNotification{
		ID:        ex.ID,
		Type:      "workflow_error",
		Title:     wfName,
		Content:   fmt.Sprintf("Workflow execution failed (mode %s)", ex.Mode),
		CreatedAt: firstNonEmpty(ex.StartedAt, ex.StoppedAt),
		IsRead:    false,
		Source:    "n8n",
		Metadata: map[string]string{
			"source":      "n8n",
			"workflow_id": ex.WorkflowID,
			"status":      ex.Status,
		},
	}
}
