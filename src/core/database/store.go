package database

import (
	"caravela-ai/src/integrations"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Store implements storage operations for generic data models
type Store struct {
	db *sql.DB
}

// NewStore creates a new store instance
func NewStore(db *sql.DB) (*Store, error) {
	if err := InitializeSchema(db); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}
	return &Store{db: db}, nil
}

// DB exposes the underlying SQLite connection for subsystems such as RAG indexing.
func (s *Store) DB() *sql.DB {
	return s.db
}

// StoreUser stores a generic user in the database
func (s *Store) StoreUser(user *integrations.GenericUser) error {
	metadata, err := json.Marshal(user.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO integration_users (id, username, email, display_name, avatar_url, status, source, metadata)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			username = excluded.username,
			email = excluded.email,
			display_name = excluded.display_name,
			avatar_url = excluded.avatar_url,
			status = excluded.status,
			metadata = excluded.metadata,
			updated_at = CURRENT_TIMESTAMP`

	_, err = s.db.Exec(query,
		user.ID,
		user.Username,
		user.Email,
		user.DisplayName,
		user.AvatarURL,
		user.Status,
		user.Metadata["source"],
		metadata,
	)
	if err != nil {
		return fmt.Errorf("failed to store user: %w", err)
	}
	return nil
}

// StoreIssue stores a generic issue in the database
func (s *Store) StoreIssue(issue *integrations.GenericIssue) error {
	metadata, err := json.Marshal(issue.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// First store the author if present
	if issue.Author != nil {
		if err := s.StoreUser(issue.Author); err != nil {
			return fmt.Errorf("failed to store issue author: %w", err)
		}
	}

	query := `
		INSERT INTO issues (id, title, description, status, priority, author_id, source, url, metadata, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			description = excluded.description,
			status = excluded.status,
			priority = excluded.priority,
			url = excluded.url,
			metadata = excluded.metadata,
			updated_at = excluded.updated_at`

	createdAt, _ := time.Parse(time.RFC3339, issue.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, issue.UpdatedAt)

	var authorID sql.NullString
	if issue.Author != nil {
		authorID.String = issue.Author.ID
		authorID.Valid = true
	}

	_, err = s.db.Exec(query,
		issue.ID,
		issue.Title,
		issue.Description,
		issue.Status,
		issue.Priority,
		authorID,
		issue.Source,
		issue.URL,
		metadata,
		createdAt,
		updatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to store issue: %w", err)
	}

	// Store comments if present
	for _, comment := range issue.Comments {
		if err := s.StoreComment(&comment, "issue", issue.ID); err != nil {
			return fmt.Errorf("failed to store issue comment: %w", err)
		}
	}

	return nil
}

// StoreComment stores a generic comment in the database
func (s *Store) StoreComment(comment *integrations.GenericComment, parentType, parentID string) error {
	metadata, err := json.Marshal(comment.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// First store the author if present
	if comment.Author != nil {
		if err := s.StoreUser(comment.Author); err != nil {
			return fmt.Errorf("failed to store comment author: %w", err)
		}
	}

	query := `
		INSERT INTO comments (
			id, content, author_id, url, file_path, start_line, end_line,
			start_column, end_column, metadata, created_at, updated_at,
			parent_type, parent_id
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			content = excluded.content,
			url = excluded.url,
			metadata = excluded.metadata,
			updated_at = excluded.updated_at`

	createdAt, _ := time.Parse(time.RFC3339, comment.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, comment.UpdatedAt)

	var authorID sql.NullString
	if comment.Author != nil {
		authorID.String = comment.Author.ID
		authorID.Valid = true
	}

	var filePath sql.NullString
	var startLine, endLine, startColumn, endColumn sql.NullInt64

	if comment.Location != nil {
		filePath.String = comment.Location.FilePath
		filePath.Valid = comment.Location.FilePath != ""
		startLine.Int64 = int64(comment.Location.StartLine)
		startLine.Valid = comment.Location.StartLine > 0
		endLine.Int64 = int64(comment.Location.EndLine)
		endLine.Valid = comment.Location.EndLine > 0
		startColumn.Int64 = int64(comment.Location.StartColumn)
		startColumn.Valid = comment.Location.StartColumn > 0
		endColumn.Int64 = int64(comment.Location.EndColumn)
		endColumn.Valid = comment.Location.EndColumn > 0
	}

	_, err = s.db.Exec(query,
		comment.ID,
		comment.Content,
		authorID,
		comment.URL,
		filePath,
		startLine,
		endLine,
		startColumn,
		endColumn,
		metadata,
		createdAt,
		updatedAt,
		parentType,
		parentID,
	)
	if err != nil {
		return fmt.Errorf("failed to store comment: %w", err)
	}

	return nil
}

// StorePullRequest stores a generic pull request in the database
func (s *Store) StorePullRequest(pr *integrations.GenericPullRequest) error {
	metadata, err := json.Marshal(pr.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// First store the author if present
	if pr.Author != nil {
		if err := s.StoreUser(pr.Author); err != nil {
			return fmt.Errorf("failed to store pull request author: %w", err)
		}
	}

	query := `
		INSERT INTO pull_requests (
			id, title, description, status, author_id, source, source_branch,
			target_branch, merge_status, pipeline_state, url, diff, metadata,
			created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			description = excluded.description,
			status = excluded.status,
			source_branch = excluded.source_branch,
			target_branch = excluded.target_branch,
			merge_status = excluded.merge_status,
			pipeline_state = excluded.pipeline_state,
			url = excluded.url,
			diff = excluded.diff,
			metadata = excluded.metadata,
			updated_at = excluded.updated_at`

	createdAt, _ := time.Parse(time.RFC3339, pr.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, pr.UpdatedAt)

	var authorID sql.NullString
	if pr.Author != nil {
		authorID.String = pr.Author.ID
		authorID.Valid = true
	}

	var diff sql.NullString
	if pr.Diff != "" {
		diff.String = pr.Diff
		diff.Valid = true
	}

	_, err = s.db.Exec(query,
		pr.ID,
		pr.Title,
		pr.Description,
		pr.Status,
		authorID,
		pr.Source,
		pr.SourceBranch,
		pr.TargetBranch,
		pr.MergeStatus,
		pr.PipelineState,
		pr.URL,
		diff,
		metadata,
		createdAt,
		updatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to store pull request: %w", err)
	}

	// Store comments if present
	for _, comment := range pr.Comments {
		if err := s.StoreComment(&comment, "pull_request", pr.ID); err != nil {
			return fmt.Errorf("failed to store pull request comment: %w", err)
		}
	}

	return nil
}

// StoreWorkItem stores a generic work item in the database
func (s *Store) StoreWorkItem(item *integrations.GenericWorkItem) error {
	metadata, err := json.Marshal(item.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// First store the author if present
	if item.Author != nil {
		if err := s.StoreUser(item.Author); err != nil {
			return fmt.Errorf("failed to store work item author: %w", err)
		}
	}

	query := `
		INSERT INTO work_items (
			id, type, title, description, status, priority, author_id,
			source, parent_id, url, due_date, metadata, created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			description = excluded.description,
			status = excluded.status,
			priority = excluded.priority,
			url = excluded.url,
			due_date = excluded.due_date,
			metadata = excluded.metadata,
			updated_at = excluded.updated_at`

	createdAt, _ := time.Parse(time.RFC3339, item.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, item.UpdatedAt)
	dueDate, _ := time.Parse(time.RFC3339, item.DueDate)

	var authorID sql.NullString
	if item.Author != nil {
		authorID.String = item.Author.ID
		authorID.Valid = true
	}

	var parentID sql.NullString
	if strings.TrimSpace(item.ParentID) != "" {
		parentID.String = strings.TrimSpace(item.ParentID)
		parentID.Valid = true
	}

	_, err = s.db.Exec(query,
		item.ID,
		item.Type,
		item.Title,
		item.Description,
		item.Status,
		item.Priority,
		authorID,
		item.Source,
		parentID,
		item.URL,
		dueDate,
		metadata,
		createdAt,
		updatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to store work item: %w", err)
	}

	// Store comments if present
	for _, comment := range item.Comments {
		if err := s.StoreComment(&comment, "work_item", item.ID); err != nil {
			return fmt.Errorf("failed to store work item comment: %w", err)
		}
	}

	return nil
}

// StoreNotification stores a generic notification in the database
func (s *Store) StoreNotification(notification *integrations.GenericNotification) error {
	metadata, err := json.Marshal(notification.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO notifications (id, type, title, content, source, url, is_read, metadata, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			content = excluded.content,
			url = excluded.url,
			is_read = excluded.is_read,
			metadata = excluded.metadata`

	createdAt, _ := time.Parse(time.RFC3339, notification.CreatedAt)

	_, err = s.db.Exec(query,
		notification.ID,
		notification.Type,
		notification.Title,
		notification.Content,
		notification.Source,
		notification.URL,
		notification.IsRead,
		metadata,
		createdAt,
	)
	if err != nil {
		return fmt.Errorf("failed to store notification: %w", err)
	}

	return nil
}

// StoreMessage stores a generic message in the database
func (s *Store) StoreMessage(message *integrations.GenericMessage) error {
	integrations.NormalizeMessageForStorage(message, "")

	metadata, err := json.Marshal(message.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// First store the author if present
	if message.Author != nil {
		if err := s.StoreUser(message.Author); err != nil {
			return fmt.Errorf("failed to store message author: %w", err)
		}
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			// We can't return the error here since we're in a defer
			// Just append it to the error message if there's already an error
			if err != sql.ErrTxDone {
				fmt.Printf("Error rolling back transaction: %v\n", err)
			}
		}
	}()

	query := `
		INSERT INTO messages (id, content, author_id, channel, thread_id, source, "type", metadata, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			content = excluded.content,
			source = excluded.source,
			"type" = excluded."type",
			metadata = excluded.metadata,
			updated_at = excluded.updated_at`

	createdAt, _ := time.Parse(time.RFC3339, message.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, message.UpdatedAt)

	var authorID sql.NullString
	if message.Author != nil {
		authorID.String = message.Author.ID
		authorID.Valid = true
	}

	_, err = tx.Exec(query,
		message.ID,
		message.Content,
		authorID,
		message.Channel,
		message.ThreadID,
		message.Source,
		message.Type,
		metadata,
		createdAt,
		updatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to store message: %w", err)
	}

	// Store attachments if present
	for _, attachment := range message.Attachments {
		if err := s.storeAttachment(tx, &attachment, message.ID); err != nil {
			return fmt.Errorf("failed to store message attachment: %w", err)
		}
	}

	// Store reactions if present
	for _, reaction := range message.Reactions {
		if err := s.storeReaction(tx, &reaction, message.ID, ""); err != nil {
			return fmt.Errorf("failed to store message reaction: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// StoreChannel stores a generic channel in the database
func (s *Store) StoreChannel(channel *integrations.GenericChannel) error {
	metadata, err := json.Marshal(channel.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO channels (id, name, description, is_private, source, metadata, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			description = excluded.description,
			is_private = excluded.is_private,
			metadata = excluded.metadata,
			updated_at = excluded.updated_at`

	createdAt, _ := time.Parse(time.RFC3339, channel.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, channel.UpdatedAt)

	_, err = s.db.Exec(query,
		channel.ID,
		channel.Name,
		channel.Description,
		channel.IsPrivate,
		channel.Source,
		metadata,
		createdAt,
		updatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to store channel: %w", err)
	}

	return nil
}

// Helper functions

func (s *Store) storeAttachment(tx *sql.Tx, attachment *integrations.Attachment, messageID string) error {
	query := `
		INSERT INTO attachments (id, type, title, url, mime_type, size, message_id)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			type = excluded.type,
			title = excluded.title,
			url = excluded.url,
			mime_type = excluded.mime_type,
			size = excluded.size`

	_, err := tx.Exec(query,
		attachment.ID,
		attachment.Type,
		attachment.Title,
		attachment.URL,
		attachment.MimeType,
		attachment.Size,
		messageID,
	)
	if err != nil {
		return fmt.Errorf("failed to store attachment: %w", err)
	}

	return nil
}

func (s *Store) storeReaction(tx *sql.Tx, reaction *integrations.Reaction, messageID, commentID string) error {
	createdAt, _ := time.Parse(time.RFC3339, reaction.CreatedAt)
	if createdAt.IsZero() {
		createdAt = time.Now()
	}

	var msgID, cmmtID sql.NullString
	if messageID != "" {
		msgID.String = messageID
		msgID.Valid = true
	}
	if commentID != "" {
		cmmtID.String = commentID
		cmmtID.Valid = true
	}

	query := `INSERT INTO reactions (emoji, count, created_at, message_id, comment_id) VALUES (?, ?, ?, ?, ?)`

	_, err := tx.Exec(query,
		reaction.Emoji,
		reaction.Count,
		createdAt,
		msgID,
		cmmtID,
	)
	if err != nil {
		return fmt.Errorf("failed to store reaction: %w", err)
	}

	return nil
}
