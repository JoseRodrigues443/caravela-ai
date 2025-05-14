package integrations

import (
	"caravela-ai/src/integrations"
	"fmt"
	"time"
)

// ToGenericUser converts a GitHub user to a generic user
func (g *GitHubIntegration) ToGenericUser(user string) *integrations.GenericUser {
	return &integrations.GenericUser{
		ID:       user,
		Username: user,
	}
}

// ToGenericComment converts a GitHub comment to a generic comment
func (g *GitHubIntegration) ToGenericComment(comment Comment) integrations.GenericComment {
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
			"source": "github",
		},
	}
}

// ToGenericPullRequest converts a GitHub pull request to a generic pull request
func (g *GitHubIntegration) ToGenericPullRequest(pr GitHubPullRequest) integrations.GenericPullRequest {
	comments := make([]integrations.GenericComment, 0, len(pr.Comments)+len(pr.ReviewThreads))
	for _, comment := range pr.Comments {
		comments = append(comments, g.ToGenericComment(comment))
	}
	for _, thread := range pr.ReviewThreads {
		comments = append(comments, g.ToGenericComment(thread))
	}

	return integrations.GenericPullRequest{
		ID:            pr.ID,
		Title:         pr.Title,
		Status:        pr.ReviewStatus,
		Author:        g.ToGenericUser(pr.Author),
		CreatedAt:     pr.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     pr.UpdatedAt.Format(time.RFC3339),
		URL:           pr.URL,
		Comments:      comments,
		Source:        "github",
		MergeStatus:   pr.Mergeable,
		PipelineState: pr.PipelineState,
		Metadata: map[string]string{
			"number": fmt.Sprint(pr.Number),
			"repo":   pr.Repository,
		},
	}
}

// ToGenericIssue converts a GitHub issue to a generic issue
func (g *GitHubIntegration) ToGenericIssue(issue Issue) integrations.GenericIssue {
	return integrations.GenericIssue{
		ID:          issue.ID,
		Title:       issue.Title,
		Description: issue.Body,
		Author:      g.ToGenericUser(issue.Repository), // This should be replaced with actual author when available
		CreatedAt:   issue.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   issue.UpdatedAt.Format(time.RFC3339),
		URL:         issue.URL,
		Labels:      issue.Labels,
		Source:      "github",
		Metadata: map[string]string{
			"number": fmt.Sprint(issue.Number),
			"repo":   issue.Repository,
		},
	}
}

// ToGenericNotification converts a GitHub security alert to a generic notification
func (g *GitHubIntegration) ToGenericNotification(alert SecurityAlert) integrations.GenericNotification {
	return integrations.GenericNotification{
		ID:        alert.ID,
		Type:      "security_alert",
		Title:     "Security Alert",
		Content:   alert.Description,
		CreatedAt: alert.CreatedAt.Format(time.RFC3339),
		URL:       alert.URL,
		IsRead:    false,
		Source:    "github",
		Metadata: map[string]string{
			"severity": alert.Severity,
			"repo":     alert.Repository,
		},
	}
}
