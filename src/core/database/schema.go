package database

import (
	"database/sql"
	"fmt"
)

// InitializeSchema creates all necessary tables for storing integration data
func InitializeSchema(db *sql.DB) error {
	// Create local users table
	if err := createLocalUsersTable(db); err != nil {
		return fmt.Errorf("failed to create local users table: %w", err)
	}

	// Create services table
	if err := createServicesTable(db); err != nil {
		return fmt.Errorf("failed to create services table: %w", err)
	}

	// Create credentials table
	if err := createCredentialsTable(db); err != nil {
		return fmt.Errorf("failed to create credentials table: %w", err)
	}

	// Create integration users table
	if err := createIntegrationUsersTable(db); err != nil {
		return fmt.Errorf("failed to create integration users table: %w", err)
	}

	// Create issues table
	if err := createIssuesTable(db); err != nil {
		return fmt.Errorf("failed to create issues table: %w", err)
	}

	// Create pull requests table
	if err := createPullRequestsTable(db); err != nil {
		return fmt.Errorf("failed to create pull requests table: %w", err)
	}

	// Create work items table
	if err := createWorkItemsTable(db); err != nil {
		return fmt.Errorf("failed to create work items table: %w", err)
	}

	// Create notifications table
	if err := createNotificationsTable(db); err != nil {
		return fmt.Errorf("failed to create notifications table: %w", err)
	}

	// Create messages table
	if err := createMessagesTable(db); err != nil {
		return fmt.Errorf("failed to create messages table: %w", err)
	}

	if err := migrateMessagesSourceType(db); err != nil {
		return fmt.Errorf("failed to migrate messages source/type: %w", err)
	}

	if err := migrateIntegrationUsersFakeSource(db); err != nil {
		return fmt.Errorf("failed to migrate integration_users fake source: %w", err)
	}

	// Create channels table
	if err := createChannelsTable(db); err != nil {
		return fmt.Errorf("failed to create channels table: %w", err)
	}

	// Create comments table
	if err := createCommentsTable(db); err != nil {
		return fmt.Errorf("failed to create comments table: %w", err)
	}

	// Create attachments table
	if err := createAttachmentsTable(db); err != nil {
		return fmt.Errorf("failed to create attachments table: %w", err)
	}

	// Create reactions table
	if err := createReactionsTable(db); err != nil {
		return fmt.Errorf("failed to create reactions table: %w", err)
	}

	// Create AI settings table
	if err := createAISettingsTable(db); err != nil {
		return fmt.Errorf("failed to create AI settings table: %w", err)
	}

	// Create integration settings table
	if err := createIntegrationSettingsTable(db); err != nil {
		return fmt.Errorf("failed to create integration settings table: %w", err)
	}

	if err := createRAGTables(db); err != nil {
		return fmt.Errorf("failed to create RAG tables: %w", err)
	}

	if err := createAgentWorkflowsTable(db); err != nil {
		return fmt.Errorf("failed to create agent_workflows table: %w", err)
	}

	return nil
}

func createAgentWorkflowsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS agent_workflows (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT,
		enabled INTEGER NOT NULL DEFAULT 1,
		source_service_id INTEGER REFERENCES services(id) ON DELETE SET NULL,
		target_service_id INTEGER REFERENCES services(id) ON DELETE SET NULL,
		trigger TEXT NOT NULL DEFAULT 'manual',
		run_interval TEXT NOT NULL DEFAULT '1h',
		system_prompt TEXT NOT NULL DEFAULT '',
		user_prompt_template TEXT NOT NULL DEFAULT '',
		allowed_service_ids TEXT,
		last_run_at TIMESTAMP,
		last_run_status TEXT,
		last_run_error TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func createRAGTables(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS rag_ingestion_cursors (
			source_table TEXT PRIMARY KEY,
			watermark_ts TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS rag_chunks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source_table TEXT NOT NULL,
			entity_id TEXT NOT NULL,
			chunk_index INTEGER NOT NULL,
			content_hash TEXT NOT NULL,
			body TEXT NOT NULL,
			metadata TEXT,
			embedding_json TEXT,
			embed_model TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(source_table, entity_id, chunk_index, content_hash)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_rag_chunks_source_entity ON rag_chunks(source_table, entity_id)`,
		`CREATE INDEX IF NOT EXISTS idx_rag_chunks_created ON rag_chunks(created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS ai_suggestions (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			summary TEXT NOT NULL,
			severity TEXT,
			category TEXT,
			evidence_chunk_ids TEXT,
			entity_refs TEXT,
			state TEXT NOT NULL DEFAULT 'active',
			tags TEXT,
			pinned_until TIMESTAMP,
			dedup_key TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ai_suggestions_state ON ai_suggestions(state)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_ai_suggestions_dedup ON ai_suggestions(dedup_key) WHERE dedup_key IS NOT NULL AND dedup_key != ''`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

func createLocalUsersTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS local_users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		email TEXT UNIQUE,
		password_hash TEXT NOT NULL,
		is_active BOOLEAN DEFAULT TRUE,
		last_login_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func createServicesTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS services (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		type TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		endpoint TEXT NOT NULL,
		active BOOLEAN DEFAULT TRUE,
		config BLOB,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func createCredentialsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS credentials (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		service_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		secret_data BLOB NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (service_id) REFERENCES services(id) ON DELETE CASCADE
	)`)
	return err
}

func createIntegrationUsersTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS integration_users (
		id TEXT PRIMARY KEY,
		username TEXT NOT NULL,
		email TEXT,
		display_name TEXT,
		avatar_url TEXT,
		status TEXT,
		source TEXT NOT NULL,
		metadata TEXT, -- JSON string
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func createIssuesTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS issues (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT,
		status TEXT NOT NULL,
		priority TEXT,
		author_id TEXT,
		source TEXT NOT NULL,
		url TEXT,
		metadata TEXT, -- JSON string
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP,
		FOREIGN KEY (author_id) REFERENCES integration_users(id)
	)`)
	return err
}

func createPullRequestsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS pull_requests (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT,
		status TEXT NOT NULL,
		author_id TEXT,
		source TEXT NOT NULL,
		source_branch TEXT NOT NULL,
		target_branch TEXT NOT NULL,
		merge_status TEXT,
		pipeline_state TEXT,
		url TEXT,
		diff TEXT,
		metadata TEXT, -- JSON string
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP,
		FOREIGN KEY (author_id) REFERENCES integration_users(id)
	)`)
	if err != nil {
		return err
	}

	// Add diff column if it doesn't exist (for existing databases)
	// SQLite doesn't support IF NOT EXISTS for ALTER TABLE, so we need to check first
	var columnExists bool
	checkQuery := `SELECT COUNT(*) FROM pragma_table_info('pull_requests') WHERE name='diff'`
	var count int
	if err := db.QueryRow(checkQuery).Scan(&count); err == nil {
		columnExists = count > 0
	}

	if !columnExists {
		_, err = db.Exec(`ALTER TABLE pull_requests ADD COLUMN diff TEXT`)
		if err != nil {
			return fmt.Errorf("failed to add diff column: %w", err)
		}
	}

	return nil
}

func createWorkItemsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS work_items (
		id TEXT PRIMARY KEY,
		type TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		status TEXT NOT NULL,
		priority TEXT,
		author_id TEXT,
		source TEXT NOT NULL,
		parent_id TEXT,
		url TEXT,
		due_date TIMESTAMP,
		metadata TEXT, -- JSON string
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP,
		FOREIGN KEY (author_id) REFERENCES integration_users(id),
		FOREIGN KEY (parent_id) REFERENCES work_items(id)
	)`)
	return err
}

func createNotificationsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS notifications (
		id TEXT PRIMARY KEY,
		type TEXT NOT NULL,
		title TEXT,
		content TEXT NOT NULL,
		source TEXT NOT NULL,
		url TEXT,
		is_read BOOLEAN DEFAULT FALSE,
		metadata TEXT, -- JSON string
		created_at TIMESTAMP NOT NULL
	)`)
	return err
}

func createMessagesTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		content TEXT NOT NULL,
		author_id TEXT,
		channel TEXT,
		thread_id TEXT,
		source TEXT,
		"type" TEXT,
		metadata TEXT, -- JSON string
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP,
		FOREIGN KEY (author_id) REFERENCES integration_users(id)
	)`)
	return err
}

// migrateMessagesSourceType adds source/type columns for databases created before those fields existed.
func migrateMessagesSourceType(db *sql.DB) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('messages') WHERE name='source'`).Scan(&n); err != nil {
		return fmt.Errorf("pragma messages.source: %w", err)
	}
	if n > 0 {
		return nil
	}
	if _, err := db.Exec(`ALTER TABLE messages ADD COLUMN source TEXT`); err != nil {
		return fmt.Errorf("add messages.source: %w", err)
	}
	if _, err := db.Exec(`ALTER TABLE messages ADD COLUMN "type" TEXT`); err != nil {
		return fmt.Errorf("add messages.type: %w", err)
	}
	// Internal/demo rows (not real integration data)
	if _, err := db.Exec(`
		UPDATE messages
		SET source = 'caravela', type = 'system'
		WHERE (metadata LIKE '%"fake":"true"%' OR metadata LIKE '%"fake": "true"%')
		  AND (source IS NULL OR TRIM(source) = '')
	`); err != nil {
		return fmt.Errorf("backfill messages source/type: %w", err)
	}
	return nil
}

// migrateIntegrationUsersFakeSource sets source for internal demo users that had no integration origin.
func migrateIntegrationUsersFakeSource(db *sql.DB) error {
	_, err := db.Exec(`
		UPDATE integration_users
		SET source = 'caravela'
		WHERE (source IS NULL OR TRIM(source) = '')
		  AND (metadata LIKE '%"fake":"true"%' OR metadata LIKE '%"fake": "true"%')
	`)
	return err
}

func createChannelsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS channels (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT,
		is_private BOOLEAN DEFAULT FALSE,
		source TEXT NOT NULL,
		metadata TEXT, -- JSON string
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP
	)`)
	return err
}

func createCommentsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS comments (
		id TEXT PRIMARY KEY,
		content TEXT NOT NULL,
		author_id TEXT,
		url TEXT,
		file_path TEXT,
		start_line INTEGER,
		end_line INTEGER,
		start_column INTEGER,
		end_column INTEGER,
		metadata TEXT, -- JSON string
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP,
		parent_type TEXT NOT NULL, -- 'issue', 'pull_request', or 'work_item'
		parent_id TEXT NOT NULL,
		FOREIGN KEY (author_id) REFERENCES integration_users(id)
	)`)
	return err
}

func createAttachmentsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS attachments (
		id TEXT PRIMARY KEY,
		type TEXT NOT NULL,
		title TEXT,
		url TEXT NOT NULL,
		mime_type TEXT,
		size INTEGER,
		message_id TEXT NOT NULL,
		FOREIGN KEY (message_id) REFERENCES messages(id) ON DELETE CASCADE
	)`)
	return err
}

func createReactionsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS reactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		emoji TEXT NOT NULL,
		count INTEGER NOT NULL DEFAULT 1,
		created_at TIMESTAMP NOT NULL,
		message_id TEXT,
		comment_id TEXT,
		FOREIGN KEY (message_id) REFERENCES messages(id) ON DELETE CASCADE,
		FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE,
		CHECK (message_id IS NOT NULL OR comment_id IS NOT NULL)
	)`)
	return err
}

func createAISettingsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS ai_settings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		allow_ai BOOLEAN DEFAULT TRUE,
		blacklist TEXT, -- JSON array of integration types
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func createIntegrationSettingsTable(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS integration_settings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		service_id INTEGER NOT NULL UNIQUE,
		fetch_interval TEXT NOT NULL DEFAULT '2h',
		enabled BOOLEAN DEFAULT TRUE,
		custom_settings BLOB, -- JSON encoded integration-specific settings
		last_fetch_time TIMESTAMP,
		last_fetch_status TEXT, -- 'success', 'error', 'running'
		last_fetch_error TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (service_id) REFERENCES services(id) ON DELETE CASCADE
	)`)
	return err
}
