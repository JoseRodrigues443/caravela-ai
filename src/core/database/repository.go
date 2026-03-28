package database

import (
	"caravela-ai/src/integrations"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// Repository provides read operations for querying stored data
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new repository instance
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// GetAllIssues retrieves all issues from the database
func (r *Repository) GetAllIssues(limit, offset int) ([]integrations.GenericIssue, error) {
	query := `
		SELECT id, title, description, status, priority, author_id, source, url, metadata, created_at, updated_at
		FROM issues
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query issues: %w", err)
	}
	defer rows.Close()

	var issues []integrations.GenericIssue
	for rows.Next() {
		var issue integrations.GenericIssue
		var authorID sql.NullString
		var metadataJSON []byte
		var createdAt, updatedAt time.Time

		err := rows.Scan(
			&issue.ID,
			&issue.Title,
			&issue.Description,
			&issue.Status,
			&issue.Priority,
			&authorID,
			&issue.Source,
			&issue.URL,
			&metadataJSON,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan issue: %w", err)
		}

		issue.CreatedAt = createdAt.Format(time.RFC3339)
		issue.UpdatedAt = updatedAt.Format(time.RFC3339)

		// Unmarshal metadata
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &issue.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal issue metadata: %w", err)
			}
		}

		// Load author if present
		if authorID.Valid {
			author, err := r.GetUserByID(authorID.String)
			if err == nil {
				issue.Author = author
			}
		}

		issues = append(issues, issue)
	}

	return issues, nil
}

// GetIssueByID retrieves a specific issue by ID
func (r *Repository) GetIssueByID(id string) (*integrations.GenericIssue, error) {
	query := `
		SELECT id, title, description, status, priority, author_id, source, url, metadata, created_at, updated_at
		FROM issues
		WHERE id = ?`

	var issue integrations.GenericIssue
	var authorID sql.NullString
	var metadataJSON []byte
	var createdAt, updatedAt time.Time

	err := r.db.QueryRow(query, id).Scan(
		&issue.ID,
		&issue.Title,
		&issue.Description,
		&issue.Status,
		&issue.Priority,
		&authorID,
		&issue.Source,
		&issue.URL,
		&metadataJSON,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("issue not found: %s", id)
		}
		return nil, fmt.Errorf("failed to query issue: %w", err)
	}

	issue.CreatedAt = createdAt.Format(time.RFC3339)
	issue.UpdatedAt = updatedAt.Format(time.RFC3339)

	// Unmarshal metadata
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &issue.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal issue metadata: %w", err)
		}
	}

	// Load author if present
	if authorID.Valid {
		author, err := r.GetUserByID(authorID.String)
		if err == nil {
			issue.Author = author
		}
	}

	// Load comments
	comments, err := r.GetCommentsByParent("issue", id)
	if err == nil {
		issue.Comments = comments
	}

	return &issue, nil
}

// GetAllPullRequests retrieves all pull requests from the database
func (r *Repository) GetAllPullRequests(limit, offset int) ([]integrations.GenericPullRequest, error) {
	query := `
		SELECT id, title, description, status, author_id, source, source_branch, target_branch,
			   merge_status, pipeline_state, url, metadata, created_at, updated_at
		FROM pull_requests
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query pull requests: %w", err)
	}
	defer rows.Close()

	var prs []integrations.GenericPullRequest
	for rows.Next() {
		var pr integrations.GenericPullRequest
		var authorID sql.NullString
		var metadataJSON []byte
		var createdAt, updatedAt time.Time

		err := rows.Scan(
			&pr.ID,
			&pr.Title,
			&pr.Description,
			&pr.Status,
			&authorID,
			&pr.Source,
			&pr.SourceBranch,
			&pr.TargetBranch,
			&pr.MergeStatus,
			&pr.PipelineState,
			&pr.URL,
			&metadataJSON,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan pull request: %w", err)
		}

		pr.CreatedAt = createdAt.Format(time.RFC3339)
		pr.UpdatedAt = updatedAt.Format(time.RFC3339)

		// Unmarshal metadata
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &pr.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal PR metadata: %w", err)
			}
		}

		// Load author if present
		if authorID.Valid {
			author, err := r.GetUserByID(authorID.String)
			if err == nil {
				pr.Author = author
			}
		}

		prs = append(prs, pr)
	}

	return prs, nil
}

// GetPullRequestByID retrieves a specific pull request by ID
func (r *Repository) GetPullRequestByID(id string) (*integrations.GenericPullRequest, error) {
	query := `
		SELECT id, title, description, status, author_id, source, source_branch, target_branch,
			   merge_status, pipeline_state, url, metadata, created_at, updated_at
		FROM pull_requests
		WHERE id = ?`

	var pr integrations.GenericPullRequest
	var authorID sql.NullString
	var metadataJSON []byte
	var createdAt, updatedAt time.Time

	err := r.db.QueryRow(query, id).Scan(
		&pr.ID,
		&pr.Title,
		&pr.Description,
		&pr.Status,
		&authorID,
		&pr.Source,
		&pr.SourceBranch,
		&pr.TargetBranch,
		&pr.MergeStatus,
		&pr.PipelineState,
		&pr.URL,
		&metadataJSON,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("pull request not found: %s", id)
		}
		return nil, fmt.Errorf("failed to query pull request: %w", err)
	}

	pr.CreatedAt = createdAt.Format(time.RFC3339)
	pr.UpdatedAt = updatedAt.Format(time.RFC3339)

	// Unmarshal metadata
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &pr.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal PR metadata: %w", err)
		}
	}

	// Load author if present
	if authorID.Valid {
		author, err := r.GetUserByID(authorID.String)
		if err == nil {
			pr.Author = author
		}
	}

	// Load comments
	comments, err := r.GetCommentsByParent("pull_request", id)
	if err == nil {
		pr.Comments = comments
	}

	return &pr, nil
}

// GetAllWorkItems retrieves all work items from the database
func (r *Repository) GetAllWorkItems(limit, offset int) ([]integrations.GenericWorkItem, error) {
	query := `
		SELECT id, type, title, description, status, priority, author_id, source, parent_id,
			   url, due_date, metadata, created_at, updated_at
		FROM work_items
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query work items: %w", err)
	}
	defer rows.Close()

	var items []integrations.GenericWorkItem
	for rows.Next() {
		var item integrations.GenericWorkItem
		var authorID sql.NullString
		var metadataJSON []byte
		var createdAt, updatedAt, dueDate time.Time

		err := rows.Scan(
			&item.ID,
			&item.Type,
			&item.Title,
			&item.Description,
			&item.Status,
			&item.Priority,
			&authorID,
			&item.Source,
			&item.ParentID,
			&item.URL,
			&dueDate,
			&metadataJSON,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan work item: %w", err)
		}

		item.CreatedAt = createdAt.Format(time.RFC3339)
		item.UpdatedAt = updatedAt.Format(time.RFC3339)
		if !dueDate.IsZero() {
			item.DueDate = dueDate.Format(time.RFC3339)
		}

		// Unmarshal metadata
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &item.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal work item metadata: %w", err)
			}
		}

		// Load author if present
		if authorID.Valid {
			author, err := r.GetUserByID(authorID.String)
			if err == nil {
				item.Author = author
			}
		}

		items = append(items, item)
	}

	return items, nil
}

// GetAllNotifications retrieves all notifications from the database
func (r *Repository) GetAllNotifications(limit, offset int, unreadOnly bool) ([]integrations.GenericNotification, error) {
	query := `
		SELECT id, type, title, content, source, url, is_read, metadata, created_at
		FROM notifications`

	if unreadOnly {
		query += " WHERE is_read = FALSE"
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query notifications: %w", err)
	}
	defer rows.Close()

	var notifications []integrations.GenericNotification
	for rows.Next() {
		var notif integrations.GenericNotification
		var metadataJSON []byte
		var createdAt time.Time

		err := rows.Scan(
			&notif.ID,
			&notif.Type,
			&notif.Title,
			&notif.Content,
			&notif.Source,
			&notif.URL,
			&notif.IsRead,
			&metadataJSON,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan notification: %w", err)
		}

		notif.CreatedAt = createdAt.Format(time.RFC3339)

		// Unmarshal metadata
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &notif.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal notification metadata: %w", err)
			}
		}

		notifications = append(notifications, notif)
	}

	return notifications, nil
}

// GetRecentNotifications retrieves notifications from the last 2 hours
func (r *Repository) GetRecentNotifications(limit int) ([]integrations.GenericNotification, error) {
	query := `
		SELECT id, type, title, content, source, url, is_read, metadata, created_at
		FROM notifications
		WHERE created_at >= datetime('now', '-2 hours')
		ORDER BY created_at DESC
		LIMIT ?`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent notifications: %w", err)
	}
	defer rows.Close()

	var notifications []integrations.GenericNotification
	for rows.Next() {
		var notif integrations.GenericNotification
		var metadataJSON []byte
		var createdAt time.Time

		err := rows.Scan(
			&notif.ID,
			&notif.Type,
			&notif.Title,
			&notif.Content,
			&notif.Source,
			&notif.URL,
			&notif.IsRead,
			&metadataJSON,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan notification: %w", err)
		}

		notif.CreatedAt = createdAt.Format(time.RFC3339)

		// Unmarshal metadata
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &notif.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal notification metadata: %w", err)
			}
		}

		notifications = append(notifications, notif)
	}

	return notifications, nil
}

// GetAllMessages retrieves all messages from the database
func (r *Repository) GetAllMessages(limit, offset int, channelID string) ([]integrations.GenericMessage, error) {
	query := `
		SELECT id, content, author_id, channel, thread_id, source, "type", metadata, created_at, updated_at
		FROM messages`

	args := []interface{}{}
	if channelID != "" {
		query += " WHERE channel = ?"
		args = append(args, channelID)
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query messages: %w", err)
	}
	defer rows.Close()

	var messages []integrations.GenericMessage
	for rows.Next() {
		var msg integrations.GenericMessage
		var authorID sql.NullString
		var source, msgType sql.NullString
		var metadataJSON []byte
		var createdAt, updatedAt time.Time

		err := rows.Scan(
			&msg.ID,
			&msg.Content,
			&authorID,
			&msg.Channel,
			&msg.ThreadID,
			&source,
			&msgType,
			&metadataJSON,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}

		msg.CreatedAt = createdAt.Format(time.RFC3339)
		msg.UpdatedAt = updatedAt.Format(time.RFC3339)
		if source.Valid {
			msg.Source = source.String
		}
		if msgType.Valid {
			msg.Type = msgType.String
		}

		// Unmarshal metadata
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &msg.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal message metadata: %w", err)
			}
		}

		// Load author if present
		if authorID.Valid {
			author, err := r.GetUserByID(authorID.String)
			if err == nil {
				msg.Author = author
			}
		}

		messages = append(messages, msg)
	}

	return messages, nil
}

// GetAllChannels retrieves all channels from the database
func (r *Repository) GetAllChannels(limit, offset int) ([]integrations.GenericChannel, error) {
	query := `
		SELECT id, name, description, is_private, source, metadata, created_at, updated_at
		FROM channels
		ORDER BY name
		LIMIT ? OFFSET ?`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query channels: %w", err)
	}
	defer rows.Close()

	var channels []integrations.GenericChannel
	for rows.Next() {
		var channel integrations.GenericChannel
		var metadataJSON []byte
		var createdAt, updatedAt time.Time

		err := rows.Scan(
			&channel.ID,
			&channel.Name,
			&channel.Description,
			&channel.IsPrivate,
			&channel.Source,
			&metadataJSON,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan channel: %w", err)
		}

		channel.CreatedAt = createdAt.Format(time.RFC3339)
		channel.UpdatedAt = updatedAt.Format(time.RFC3339)

		// Unmarshal metadata
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &channel.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal channel metadata: %w", err)
			}
		}

		channels = append(channels, channel)
	}

	return channels, nil
}

// GetUserByID retrieves a specific user by ID
func (r *Repository) GetUserByID(id string) (*integrations.GenericUser, error) {
	query := `
		SELECT id, username, email, display_name, avatar_url, status, metadata
		FROM integration_users
		WHERE id = ?`

	var user integrations.GenericUser
	var metadataJSON []byte

	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.DisplayName,
		&user.AvatarURL,
		&user.Status,
		&metadataJSON,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found: %s", id)
		}
		return nil, fmt.Errorf("failed to query user: %w", err)
	}

	// Unmarshal metadata
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &user.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal user metadata: %w", err)
		}
	}

	return &user, nil
}

// GetCommentsByParent retrieves comments for a given parent (issue, pull_request, work_item)
func (r *Repository) GetCommentsByParent(parentType, parentID string) ([]integrations.GenericComment, error) {
	query := `
		SELECT id, content, author_id, url, file_path, start_line, end_line,
			   start_column, end_column, metadata, created_at, updated_at
		FROM comments
		WHERE parent_type = ? AND parent_id = ?
		ORDER BY created_at ASC`

	rows, err := r.db.Query(query, parentType, parentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query comments: %w", err)
	}
	defer rows.Close()

	var comments []integrations.GenericComment
	for rows.Next() {
		var comment integrations.GenericComment
		var authorID sql.NullString
		var metadataJSON []byte
		var createdAt, updatedAt time.Time
		var filePath sql.NullString
		var startLine, endLine, startColumn, endColumn sql.NullInt64

		err := rows.Scan(
			&comment.ID,
			&comment.Content,
			&authorID,
			&comment.URL,
			&filePath,
			&startLine,
			&endLine,
			&startColumn,
			&endColumn,
			&metadataJSON,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}

		comment.CreatedAt = createdAt.Format(time.RFC3339)
		comment.UpdatedAt = updatedAt.Format(time.RFC3339)

		// Unmarshal metadata
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &comment.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal comment metadata: %w", err)
			}
		}

		// Load author if present
		if authorID.Valid {
			author, err := r.GetUserByID(authorID.String)
			if err == nil {
				comment.Author = author
			}
		}

		// Load location if present
		if filePath.Valid {
			comment.Location = &integrations.CommentLocation{
				FilePath:    filePath.String,
				StartLine:   int(startLine.Int64),
				EndLine:     int(endLine.Int64),
				StartColumn: int(startColumn.Int64),
				EndColumn:   int(endColumn.Int64),
			}
		}

		comments = append(comments, comment)
	}

	return comments, nil
}

// GetStats retrieves summary statistics about stored data
func (r *Repository) GetStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Count issues
	var issueCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM issues").Scan(&issueCount); err != nil {
		return nil, fmt.Errorf("failed to count issues: %w", err)
	}
	stats["issues"] = issueCount

	// Count pull requests
	var prCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM pull_requests").Scan(&prCount); err != nil {
		return nil, fmt.Errorf("failed to count pull requests: %w", err)
	}
	stats["pull_requests"] = prCount

	// Count work items
	var workItemCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM work_items").Scan(&workItemCount); err != nil {
		return nil, fmt.Errorf("failed to count work items: %w", err)
	}
	stats["work_items"] = workItemCount

	// Count notifications
	var notificationCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM notifications").Scan(&notificationCount); err != nil {
		return nil, fmt.Errorf("failed to count notifications: %w", err)
	}
	stats["notifications"] = notificationCount

	// Count unread notifications
	var unreadCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM notifications WHERE is_read = FALSE").Scan(&unreadCount); err != nil {
		return nil, fmt.Errorf("failed to count unread notifications: %w", err)
	}
	stats["unread_notifications"] = unreadCount

	// Count messages
	var messageCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM messages").Scan(&messageCount); err != nil {
		return nil, fmt.Errorf("failed to count messages: %w", err)
	}
	stats["messages"] = messageCount

	// Count channels
	var channelCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM channels").Scan(&channelCount); err != nil {
		return nil, fmt.Errorf("failed to count channels: %w", err)
	}
	stats["channels"] = channelCount

	// Count users
	var userCount int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM integration_users").Scan(&userCount); err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}
	stats["users"] = userCount

	// Active integrations (registered services)
	var activeIntegrations int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM services WHERE active = TRUE").Scan(&activeIntegrations); err != nil {
		return nil, fmt.Errorf("failed to count active services: %w", err)
	}
	stats["active_integrations"] = activeIntegrations

	// Enabled agent workflows (user-defined AI + action automation)
	var activeWorkflows int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM agent_workflows WHERE enabled = 1`).Scan(&activeWorkflows); err != nil {
		// Table may be missing on very old DBs before migration; fall back to integration sync count
		var syncCount int
		_ = r.db.QueryRow(`
			SELECT COUNT(*) FROM integration_settings iset
			INNER JOIN services s ON iset.service_id = s.id
			WHERE iset.enabled = TRUE AND s.active = TRUE
		`).Scan(&syncCount)
		stats["active_workflows"] = syncCount
	} else {
		stats["active_workflows"] = activeWorkflows
	}

	return stats, nil
}
