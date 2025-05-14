package integrations

import (
	"caravela-ai/src/integrations"
	"time"

	"fmt"
)

// ToGenericUser converts a GitLab user to a generic user
func (g *GitLabIntegration) ToGenericUser(user string) *integrations.GenericUser {
	return &integrations.GenericUser{
		ID:       user,
		Username: user,
	}
}

// ToGenericComment converts a GitLab comment to a generic comment
func (g *GitLabIntegration) ToGenericComment(comment Comment) integrations.GenericComment {
	return integrations.GenericComment{
		ID:        comment.ID,
		Content:   comment.Body,
		Author:    g.ToGenericUser(comment.Author),
		CreatedAt: comment.CreatedAt.Format(time.RFC3339),
		URL:       comment.URL,
		Location: &integrations.CommentLocation{
			FilePath:  comment.Path,
			StartLine: comment.Line,
		},
		Metadata: map[string]string{
			"source": "gitlab",
		},
	}
}

// ToGenericPullRequest converts a GitLab merge request to a generic pull request
func (g *GitLabIntegration) ToGenericPullRequest(mr GitLabMergeRequest) integrations.GenericPullRequest {
	comments := make([]integrations.GenericComment, 0, len(mr.Comments)+len(mr.Discussions))
	for _, comment := range mr.Comments {
		comments = append(comments, g.ToGenericComment(comment))
	}
	for _, discussion := range mr.Discussions {
		comments = append(comments, g.ToGenericComment(discussion))
	}

	return integrations.GenericPullRequest{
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
			"iid":     fmt.Sprint(mr.IID),
			"project": mr.Project,
		},
	}
}

// ToGenericIssue converts a GitLab issue to a generic issue
func (g *GitLabIntegration) ToGenericIssue(issue GitLabIssue) integrations.GenericIssue {
	return integrations.GenericIssue{
		ID:          issue.ID,
		Title:       issue.Title,
		Description: issue.Description,
		Status:      issue.State,
		CreatedAt:   issue.CreatedAt,
		UpdatedAt:   issue.UpdatedAt,
		URL:         issue.WebURL,
		Labels:      issue.Labels,
		Source:      "gitlab",
		Metadata: map[string]string{
			"iid":     fmt.Sprint(issue.IID),
			"project": issue.Project,
		},
	}
}

// ToGenericNotification converts a GitLab notification to a generic notification
func (g *GitLabIntegration) ToGenericNotification(notif GitLabNotification) integrations.GenericNotification {
	return integrations.GenericNotification{
		ID:        notif.ID,
		Title:     notif.Title,
		Content:   notif.Message,
		Type:      "gitlab_notification",
		CreatedAt: notif.CreatedAt,
		URL:       notif.URL,
	}
}
