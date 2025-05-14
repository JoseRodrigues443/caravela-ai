package integrations

import (
	"time"
)

// ToGenericUser converts a GitLab user to a generic user
func (g *GitLabIntegration) ToGenericUser(user string) *GenericUser {
	return &GenericUser{
		ID:       user,
		Username: user,
		Source:   "gitlab",
	}
}

// ToGenericComment converts a GitLab comment to a generic comment
func (g *GitLabIntegration) ToGenericComment(comment Comment) GenericComment {
	return GenericComment{
		ID:        comment.ID,
		Content:   comment.Body,
		Author:    g.ToGenericUser(comment.Author),
		CreatedAt: comment.CreatedAt.Format(time.RFC3339),
		URL:       comment.URL,
		Location: &CommentLocation{
			FilePath:  comment.Path,
			StartLine: comment.Line,
		},
		Metadata: map[string]string{
			"source": "gitlab",
		},
	}
}

// ToGenericPullRequest converts a GitLab merge request to a generic pull request
func (g *GitLabIntegration) ToGenericPullRequest(mr GitLabMergeRequest) GenericPullRequest {
	comments := make([]GenericComment, 0, len(mr.Comments)+len(mr.Discussions))
	for _, comment := range mr.Comments {
		comments = append(comments, g.ToGenericComment(comment))
	}
	for _, discussion := range mr.Discussions {
		comments = append(comments, g.ToGenericComment(discussion))
	}

	return GenericPullRequest{
		ID:            mr.ID,
		Title:         mr.Title,
		Status:        mr.ReviewState,
		Author:        g.ToGenericUser(mr.Author),
		CreatedAt:     mr.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     mr.UpdatedAt.Format(time.RFC3339),
		URL:           mr.WebURL,
		Comments:      comments,
		Source:        "gitlab",
		MergeStatus:   mr.MergeStatus,
		PipelineState: mr.PipelineState,
		Metadata: map[string]string{
			"iid":     string(mr.IID),
			"project": mr.Project,
		},
	}
}

// ToGenericIssue converts a GitLab issue to a generic issue
func (g *GitLabIntegration) ToGenericIssue(issue Issue) GenericIssue {
	return GenericIssue{
		ID:          issue.ID,
		Title:       issue.Title,
		Description: issue.Body,
		Author:      g.ToGenericUser(issue.Project), // This should be replaced with actual author when available
		CreatedAt:   issue.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   issue.UpdatedAt.Format(time.RFC3339),
		URL:         issue.WebURL,
		Labels:      issue.Labels,
		Source:      "gitlab",
		Metadata: map[string]string{
			"iid":     string(issue.IID),
			"project": issue.Project,
		},
	}
}

// ToGenericNotification converts a GitLab security alert to a generic notification
func (g *GitLabIntegration) ToGenericNotification(alert SecurityAlert) GenericNotification {
	return GenericNotification{
		ID:        alert.ID,
		Type:      "security_alert",
		Title:     "Security Alert",
		Content:   alert.Description,
		CreatedAt: alert.CreatedAt.Format(time.RFC3339),
		URL:       alert.URL,
		IsRead:    false,
		Source:    "gitlab",
		Metadata: map[string]string{
			"severity": alert.Severity,
			"project": alert.Project,
		},
	}
} 