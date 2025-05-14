package integrations

import (
	"caravela-ai/src/integrations"
	"time"
)

// ToGenericUser converts a Jira user string to a generic user
func (j *JiraIntegration) ToGenericUser(user string) *integrations.GenericUser {
	return &integrations.GenericUser{
		ID:       user,
		Username: user,
	}
}

// ToGenericComment converts a Jira comment to a generic comment
func (j *JiraIntegration) ToGenericComment(comment Comment) integrations.GenericComment {
	return integrations.GenericComment{
		ID:        comment.ID,
		Content:   comment.Body,
		Author:    j.ToGenericUser(comment.Author),
		CreatedAt: comment.CreatedAt.Format(time.RFC3339),
		URL:       comment.URL,
		Metadata: map[string]string{
			"source": "jira",
		},
	}
}

// ToGenericIssue converts a Jira issue to a generic issue
func (j *JiraIntegration) ToGenericIssue(issue JiraIssue) integrations.GenericIssue {
	comments := make([]integrations.GenericComment, 0, len(issue.Comments))
	for _, comment := range issue.Comments {
		comments = append(comments, j.ToGenericComment(comment))
	}

	assignees := make([]*integrations.GenericUser, 0)
	if issue.Assignee != "" {
		assignees = append(assignees, j.ToGenericUser(issue.Assignee))
	}

	return integrations.GenericIssue{
		ID:          issue.ID,
		Title:       issue.Summary,
		Description: issue.Description,
		Status:      issue.Status,
		Priority:    issue.Priority,
		Author:      j.ToGenericUser(issue.Reporter),
		Assignees:   assignees,
		Labels:      issue.Labels,
		CreatedAt:   issue.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   issue.UpdatedAt.Format(time.RFC3339),
		URL:         issue.URL,
		Comments:    comments,
		Source:      "jira",
		Metadata: map[string]string{
			"key":        issue.Key,
			"project":    issue.Project,
			"issue_type": issue.IssueType,
		},
	}
}

// ToGenericWorkItem converts a Jira issue to a generic work item
func (j *JiraIntegration) ToGenericWorkItem(issue JiraIssue) integrations.GenericWorkItem {
	comments := make([]integrations.GenericComment, 0, len(issue.Comments))
	for _, comment := range issue.Comments {
		comments = append(comments, j.ToGenericComment(comment))
	}

	assignees := make([]*integrations.GenericUser, 0)
	if issue.Assignee != "" {
		assignees = append(assignees, j.ToGenericUser(issue.Assignee))
	}

	return integrations.GenericWorkItem{
		ID:          issue.ID,
		Type:        issue.IssueType,
		Title:       issue.Summary,
		Description: issue.Description,
		Status:      issue.Status,
		Priority:    issue.Priority,
		Author:      j.ToGenericUser(issue.Reporter),
		Assignees:   assignees,
		Labels:      issue.Labels,
		CreatedAt:   issue.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   issue.UpdatedAt.Format(time.RFC3339),
		URL:         issue.URL,
		Comments:    comments,
		Source:      "jira",
		Metadata: map[string]string{
			"key":     issue.Key,
			"project": issue.Project,
		},
	}
}

// ToGenericNotification converts a Jira status change to a generic notification
func (j *JiraIntegration) ToGenericNotification(change StatusChange) integrations.GenericNotification {
	return integrations.GenericNotification{
		ID:        change.IssueID,
		Type:      "status_change",
		Title:     "Status Change: " + change.Summary,
		Content:   "Status changed from " + change.OldStatus + " to " + change.NewStatus,
		CreatedAt: change.ChangedAt.Format(time.RFC3339),
		URL:       change.URL,
		IsRead:    false,
		Source:    "jira",
		Metadata: map[string]string{
			"issue_key":  change.IssueKey,
			"changed_by": change.ChangedBy,
			"old_status": change.OldStatus,
			"new_status": change.NewStatus,
		},
	}
}
