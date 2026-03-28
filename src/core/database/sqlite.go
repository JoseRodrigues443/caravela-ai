package database

import (
	"caravela-ai/src/core/crypto"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// sqliteConnectionString adds busy_timeout and WAL so RAG ingest can run soon after
// integration fetches without immediate "database is locked" errors.
func sqliteConnectionString(path string) string {
	if path == "" {
		return path
	}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_busy_timeout=10000&_journal_mode=WAL&_foreign_keys=ON"
}

// SQLiteStore implements the DataStore interface using SQLite
type SQLiteStore struct {
	db        *sql.DB
	encryptor *crypto.Encryptor
	store     *Store
}

// NewSQLiteStore creates a new SQLite data store
func NewSQLiteStore(dbPath string, masterPassword string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", sqliteConnectionString(dbPath))
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	encryptor, err := crypto.NewEncryptor(masterPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to create encryptor: %w", err)
	}

	store, err := NewStore(db)
	if err != nil {
		return nil, fmt.Errorf("failed to create store: %w", err)
	}

	return &SQLiteStore{
		db:        db,
		encryptor: encryptor,
		store:     store,
	}, nil
}

// Close closes the database connection
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// GetStore returns the generic data store
func (s *SQLiteStore) GetStore() *Store {
	return s.store
}

// User operations
func (s *SQLiteStore) GetUserByID(id int64) (*LocalUser, error) {
	query := `SELECT id, username, email, password_hash, is_active, last_login_at, created_at, updated_at 
             FROM local_users WHERE id = ?`
	row := s.db.QueryRow(query, id)

	var user LocalUser
	var lastLoginAt sql.NullTime
	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.IsActive,
		&lastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return &user, nil
}

func (s *SQLiteStore) GetUserByUsername(username string) (*LocalUser, error) {
	query := `SELECT id, username, email, password_hash, is_active, last_login_at, created_at, updated_at 
             FROM local_users WHERE username = ?`
	row := s.db.QueryRow(query, username)

	var user LocalUser
	var lastLoginAt sql.NullTime
	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.IsActive,
		&lastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return &user, nil
}

func (s *SQLiteStore) CreateUser(user *LocalUser) error {
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	query := `INSERT INTO local_users (username, email, password_hash, is_active, created_at, updated_at) 
             VALUES (?, ?, ?, ?, ?, ?)`
	result, err := s.db.Exec(query,
		user.Username,
		user.Email,
		user.PasswordHash,
		user.IsActive,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get user ID: %w", err)
	}
	user.ID = id

	return nil
}

func (s *SQLiteStore) UpdateUser(user *LocalUser) error {
	user.UpdatedAt = time.Now()

	query := `UPDATE local_users 
             SET username = ?, email = ?, password_hash = ?, is_active = ?, updated_at = ? 
             WHERE id = ?`
	_, err := s.db.Exec(query,
		user.Username,
		user.Email,
		user.PasswordHash,
		user.IsActive,
		user.UpdatedAt,
		user.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (s *SQLiteStore) DeleteUser(id int64) error {
	query := `DELETE FROM local_users WHERE id = ?`
	_, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

func (s *SQLiteStore) UpdateUserLastLogin(id int64) error {
	now := time.Now()
	query := `UPDATE local_users SET last_login_at = ? WHERE id = ?`
	_, err := s.db.Exec(query, now, id)
	if err != nil {
		return fmt.Errorf("failed to update user last login: %w", err)
	}
	return nil
}

// Service operations
func (s *SQLiteStore) GetServices() ([]Service, error) {
	query := `SELECT id, type, name, description, endpoint, active, config, created_at, updated_at FROM services`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get services: %w", err)
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var service Service
		err := rows.Scan(
			&service.ID, &service.Type, &service.Name, &service.Description,
			&service.Endpoint, &service.Active, &service.Config,
			&service.CreatedAt, &service.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan service row: %w", err)
		}
		services = append(services, service)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating service rows: %w", err)
	}

	return services, nil
}

func (s *SQLiteStore) GetServicesByType(serviceType string) ([]Service, error) {
	query := `SELECT id, type, name, description, endpoint, active, config, created_at, updated_at 
			  FROM services WHERE type = ?`
	rows, err := s.db.Query(query, serviceType)
	if err != nil {
		return nil, fmt.Errorf("failed to get services by type: %w", err)
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var service Service
		err := rows.Scan(
			&service.ID, &service.Type, &service.Name, &service.Description,
			&service.Endpoint, &service.Active, &service.Config,
			&service.CreatedAt, &service.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan service row: %w", err)
		}
		services = append(services, service)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating service rows: %w", err)
	}

	return services, nil
}

func (s *SQLiteStore) GetServiceByID(id int64) (*Service, error) {
	query := `SELECT id, type, name, description, endpoint, active, config, created_at, updated_at 
			  FROM services WHERE id = ?`
	row := s.db.QueryRow(query, id)

	var service Service
	err := row.Scan(
		&service.ID, &service.Type, &service.Name, &service.Description,
		&service.Endpoint, &service.Active, &service.Config,
		&service.CreatedAt, &service.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Service not found
		}
		return nil, fmt.Errorf("failed to get service: %w", err)
	}

	return &service, nil
}

func (s *SQLiteStore) CreateService(service *Service) error {
	now := time.Now()
	service.CreatedAt = now
	service.UpdatedAt = now

	query := `INSERT INTO services (type, name, description, endpoint, active, config, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := s.db.Exec(
		query,
		service.Type, service.Name, service.Description,
		service.Endpoint, service.Active, service.Config,
		service.CreatedAt, service.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create service: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get service ID: %w", err)
	}
	service.ID = id

	return nil
}

func (s *SQLiteStore) UpdateService(service *Service) error {
	service.UpdatedAt = time.Now()

	query := `UPDATE services SET type = ?, name = ?, description = ?, endpoint = ?, 
			  active = ?, config = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.Exec(
		query,
		service.Type, service.Name, service.Description,
		service.Endpoint, service.Active, service.Config,
		service.UpdatedAt, service.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update service: %w", err)
	}

	return nil
}

func (s *SQLiteStore) DeleteService(id int64) error {
	query := `DELETE FROM services WHERE id = ?`
	_, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete service: %w", err)
	}
	return nil
}

// Credential operations
func (s *SQLiteStore) GetCredentialsByServiceID(serviceID int64) ([]Credential, error) {
	query := `SELECT id, service_id, name, description, secret_data, created_at, updated_at 
			  FROM credentials WHERE service_id = ?`
	rows, err := s.db.Query(query, serviceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get credentials: %w", err)
	}
	defer rows.Close()

	var credentials []Credential
	for rows.Next() {
		var cred Credential
		err := rows.Scan(
			&cred.ID, &cred.ServiceID, &cred.Name, &cred.Description,
			&cred.SecretData, &cred.CreatedAt, &cred.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan credential row: %w", err)
		}
		credentials = append(credentials, cred)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating credential rows: %w", err)
	}

	return credentials, nil
}

func (s *SQLiteStore) GetCredentialByID(id int64) (*Credential, error) {
	query := `SELECT id, service_id, name, description, secret_data, created_at, updated_at 
			  FROM credentials WHERE id = ?`
	row := s.db.QueryRow(query, id)

	var cred Credential
	err := row.Scan(
		&cred.ID, &cred.ServiceID, &cred.Name, &cred.Description,
		&cred.SecretData, &cred.CreatedAt, &cred.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Credential not found
		}
		return nil, fmt.Errorf("failed to get credential: %w", err)
	}

	return &cred, nil
}

func (s *SQLiteStore) CreateCredential(cred *Credential) error {
	now := time.Now()
	cred.CreatedAt = now
	cred.UpdatedAt = now

	query := `INSERT INTO credentials (service_id, name, description, secret_data, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?, ?)`
	result, err := s.db.Exec(
		query,
		cred.ServiceID, cred.Name, cred.Description,
		cred.SecretData, cred.CreatedAt, cred.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create credential: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get credential ID: %w", err)
	}
	cred.ID = id

	return nil
}

func (s *SQLiteStore) UpdateCredential(cred *Credential) error {
	cred.UpdatedAt = time.Now()

	query := `UPDATE credentials SET name = ?, description = ?, secret_data = ?, updated_at = ? 
			  WHERE id = ?`
	_, err := s.db.Exec(
		query,
		cred.Name, cred.Description, cred.SecretData,
		cred.UpdatedAt, cred.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update credential: %w", err)
	}

	return nil
}

func (s *SQLiteStore) DeleteCredential(id int64) error {
	query := `DELETE FROM credentials WHERE id = ?`
	_, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete credential: %w", err)
	}
	return nil
}

// OpenDB opens a database connection without encryption (for read-only API access)
func OpenDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", sqliteConnectionString(dbPath))
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Initialize schema if needed
	if err := InitializeSchema(db); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return db, nil
}

// NewDataStoreFromDB creates a DataStore from an existing database connection
func NewDataStoreFromDB(db *sql.DB) (DataStore, error) {
	store, err := NewStore(db)
	if err != nil {
		return nil, fmt.Errorf("failed to create store: %w", err)
	}

	// Create a simple encryptor for non-encrypted operations
	encryptor, err := crypto.NewEncryptor("")
	if err != nil {
		return nil, fmt.Errorf("failed to create encryptor: %w", err)
	}

	return &SQLiteStore{
		db:        db,
		encryptor: encryptor,
		store:     store,
	}, nil
}

// AI Settings operations
func (s *SQLiteStore) GetAISettings() (*AISettings, error) {
	query := `SELECT id, allow_ai, blacklist, created_at, updated_at FROM ai_settings LIMIT 1`
	row := s.db.QueryRow(query)

	var settings AISettings
	var blacklistJSON string
	err := row.Scan(
		&settings.ID,
		&settings.AllowAI,
		&blacklistJSON,
		&settings.CreatedAt,
		&settings.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Return default settings if none exist
			return &AISettings{
				ID:        1,
				AllowAI:   true,
				Blacklist: []string{},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		}
		return nil, fmt.Errorf("failed to get AI settings: %w", err)
	}

	// Parse blacklist JSON
	if blacklistJSON != "" {
		if err := json.Unmarshal([]byte(blacklistJSON), &settings.Blacklist); err != nil {
			return nil, fmt.Errorf("failed to unmarshal blacklist: %w", err)
		}
	}

	return &settings, nil
}

func (s *SQLiteStore) CreateAISettings(settings *AISettings) error {
	now := time.Now()
	settings.CreatedAt = now
	settings.UpdatedAt = now

	// Marshal blacklist to JSON
	blacklistJSON, err := json.Marshal(settings.Blacklist)
	if err != nil {
		return fmt.Errorf("failed to marshal blacklist: %w", err)
	}

	query := `INSERT INTO ai_settings (allow_ai, blacklist, created_at, updated_at) 
			  VALUES (?, ?, ?, ?)`
	result, err := s.db.Exec(
		query,
		settings.AllowAI,
		blacklistJSON,
		settings.CreatedAt,
		settings.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create AI settings: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get AI settings ID: %w", err)
	}
	settings.ID = id

	return nil
}

func (s *SQLiteStore) UpdateAISettings(settings *AISettings) error {
	settings.UpdatedAt = time.Now()

	// Marshal blacklist to JSON
	blacklistJSON, err := json.Marshal(settings.Blacklist)
	if err != nil {
		return fmt.Errorf("failed to marshal blacklist: %w", err)
	}

	// Use INSERT OR REPLACE to handle both create and update cases
	query := `INSERT OR REPLACE INTO ai_settings (id, allow_ai, blacklist, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?)`
	_, err = s.db.Exec(
		query,
		settings.ID,
		settings.AllowAI,
		blacklistJSON,
		settings.CreatedAt,
		settings.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update AI settings: %w", err)
	}

	return nil
}

// GetIntegrationSettings retrieves integration settings for a specific service
func (s *SQLiteStore) GetIntegrationSettings(serviceID int64) (*IntegrationSettings, error) {
	query := `SELECT id, service_id, fetch_interval, enabled, custom_settings, 
			  last_fetch_time, last_fetch_status, last_fetch_error, created_at, updated_at 
			  FROM integration_settings WHERE service_id = ?`

	var settings IntegrationSettings
	var customSettingsData []byte
	var lastFetchTime sql.NullTime

	err := s.db.QueryRow(query, serviceID).Scan(
		&settings.ID,
		&settings.ServiceID,
		&settings.FetchInterval,
		&settings.Enabled,
		&customSettingsData,
		&lastFetchTime,
		&settings.LastFetchStatus,
		&settings.LastFetchError,
		&settings.CreatedAt,
		&settings.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil // No settings found
	} else if err != nil {
		return nil, fmt.Errorf("failed to get integration settings: %w", err)
	}

	settings.CustomSettings = customSettingsData
	if lastFetchTime.Valid {
		settings.LastFetchTime = &lastFetchTime.Time
	}

	return &settings, nil
}

// GetAllIntegrationSettings retrieves all integration settings
func (s *SQLiteStore) GetAllIntegrationSettings() ([]IntegrationSettings, error) {
	query := `SELECT id, service_id, fetch_interval, enabled, custom_settings, 
			  last_fetch_time, last_fetch_status, last_fetch_error, created_at, updated_at 
			  FROM integration_settings ORDER BY created_at ASC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query integration settings: %w", err)
	}
	defer rows.Close()

	var settings []IntegrationSettings
	for rows.Next() {
		var setting IntegrationSettings
		var customSettingsData []byte
		var lastFetchTime sql.NullTime

		err := rows.Scan(
			&setting.ID,
			&setting.ServiceID,
			&setting.FetchInterval,
			&setting.Enabled,
			&customSettingsData,
			&lastFetchTime,
			&setting.LastFetchStatus,
			&setting.LastFetchError,
			&setting.CreatedAt,
			&setting.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan integration settings: %w", err)
		}

		setting.CustomSettings = customSettingsData
		if lastFetchTime.Valid {
			setting.LastFetchTime = &lastFetchTime.Time
		}

		settings = append(settings, setting)
	}

	return settings, nil
}

// CreateIntegrationSettings creates new integration settings
func (s *SQLiteStore) CreateIntegrationSettings(settings *IntegrationSettings) error {
	now := time.Now()
	settings.CreatedAt = now
	settings.UpdatedAt = now

	query := `INSERT INTO integration_settings (service_id, fetch_interval, enabled, custom_settings, 
			  last_fetch_time, last_fetch_status, last_fetch_error, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := s.db.Exec(
		query,
		settings.ServiceID,
		settings.FetchInterval,
		settings.Enabled,
		settings.CustomSettings,
		settings.LastFetchTime,
		settings.LastFetchStatus,
		settings.LastFetchError,
		settings.CreatedAt,
		settings.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create integration settings: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get integration settings ID: %w", err)
	}
	settings.ID = id

	return nil
}

// UpdateIntegrationSettings updates existing integration settings
func (s *SQLiteStore) UpdateIntegrationSettings(settings *IntegrationSettings) error {
	settings.UpdatedAt = time.Now()

	query := `UPDATE integration_settings SET 
			  fetch_interval = ?, enabled = ?, custom_settings = ?, 
			  last_fetch_time = ?, last_fetch_status = ?, last_fetch_error = ?, 
			  updated_at = ? 
			  WHERE service_id = ?`

	_, err := s.db.Exec(
		query,
		settings.FetchInterval,
		settings.Enabled,
		settings.CustomSettings,
		settings.LastFetchTime,
		settings.LastFetchStatus,
		settings.LastFetchError,
		settings.UpdatedAt,
		settings.ServiceID,
	)
	if err != nil {
		return fmt.Errorf("failed to update integration settings: %w", err)
	}

	return nil
}

// DeleteIntegrationSettings deletes integration settings for a service
func (s *SQLiteStore) DeleteIntegrationSettings(serviceID int64) error {
	query := `DELETE FROM integration_settings WHERE service_id = ?`
	_, err := s.db.Exec(query, serviceID)
	if err != nil {
		return fmt.Errorf("failed to delete integration settings: %w", err)
	}
	return nil
}

// GetIntegrationSettingsForScheduling retrieves all enabled integration settings that need scheduling
func (s *SQLiteStore) GetIntegrationSettingsForScheduling() ([]IntegrationSettings, error) {
	query := `SELECT iset.id, iset.service_id, iset.fetch_interval, iset.enabled, iset.custom_settings, 
			  iset.last_fetch_time, iset.last_fetch_status, iset.last_fetch_error, 
			  iset.created_at, iset.updated_at 
			  FROM integration_settings iset
			  INNER JOIN services s ON iset.service_id = s.id
			  WHERE iset.enabled = TRUE AND s.active = TRUE
			  ORDER BY iset.last_fetch_time ASC NULLS FIRST`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query integration settings for scheduling: %w", err)
	}
	defer rows.Close()

	var settings []IntegrationSettings
	for rows.Next() {
		var setting IntegrationSettings
		var customSettingsData []byte
		var lastFetchTime sql.NullTime

		err := rows.Scan(
			&setting.ID,
			&setting.ServiceID,
			&setting.FetchInterval,
			&setting.Enabled,
			&customSettingsData,
			&lastFetchTime,
			&setting.LastFetchStatus,
			&setting.LastFetchError,
			&setting.CreatedAt,
			&setting.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan integration settings: %w", err)
		}

		setting.CustomSettings = customSettingsData
		if lastFetchTime.Valid {
			setting.LastFetchTime = &lastFetchTime.Time
		}

		settings = append(settings, setting)
	}

	return settings, nil
}

// Dev Mode operations
func (s *SQLiteStore) GetTables() ([]string, error) {
	query := "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("failed to scan table name: %w", err)
		}
		tables = append(tables, name)
	}

	return tables, nil
}

const devAllMaxRowsPerTable = 5000

func validateDevTableName(tableName string) error {
	if tableName == "" {
		return fmt.Errorf("invalid table name")
	}
	for _, c := range tableName {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return fmt.Errorf("invalid table name")
		}
	}
	return nil
}

// sqliteQuoteIdent wraps a table or column name for use in SQLite SQL (reserved words like "all").
func sqliteQuoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func (s *SQLiteStore) tableColumnSet(tableName string) (map[string]bool, error) {
	if err := validateDevTableName(tableName); err != nil {
		return nil, err
	}
	pragmaRows, err := s.db.Query(fmt.Sprintf("PRAGMA table_info(%s)", sqliteQuoteIdent(tableName)))
	if err != nil {
		return nil, fmt.Errorf("failed to read table columns: %w", err)
	}
	defer pragmaRows.Close()

	cols := make(map[string]bool)
	for pragmaRows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := pragmaRows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return nil, fmt.Errorf("failed to scan pragma: %w", err)
		}
		cols[strings.ToLower(name)] = true
	}
	return cols, pragmaRows.Err()
}

// matchesSyntheticTypeFilter matches a user "type" filter to a table that has no `type` column (e.g. issues → "issue").
func matchesSyntheticTypeFilter(tableName, filter string) bool {
	f := strings.TrimSpace(strings.ToLower(filter))
	t := strings.TrimSpace(strings.ToLower(tableName))
	if f == "" {
		return true
	}
	if f == t {
		return true
	}
	if strings.TrimSuffix(t, "s") == f {
		return true
	}
	if strings.TrimSuffix(f, "s") == t {
		return true
	}
	tf := strings.ReplaceAll(t, "_", "")
	ff := strings.ReplaceAll(f, "_", "")
	if tf == ff {
		return true
	}
	if strings.TrimSuffix(tf, "s") == ff {
		return true
	}
	if strings.TrimSuffix(ff, "s") == tf {
		return true
	}
	return false
}

func appendDevFilters(cols map[string]bool, tableName string, filters map[string]string) (conditions []string, args []interface{}, skipTable bool) {
	if val := strings.TrimSpace(filters["type"]); val != "" {
		if cols["type"] {
			conditions = append(conditions, `"type" = ?`)
			args = append(args, val)
		} else if !matchesSyntheticTypeFilter(tableName, val) {
			return nil, nil, true
		}
	}
	if val := strings.TrimSpace(filters["source"]); val != "" {
		if !cols["source"] {
			return nil, nil, true
		}
		conditions = append(conditions, "source = ?")
		args = append(args, val)
	}
	if val := strings.TrimSpace(filters["created_at_after"]); val != "" {
		if !cols["created_at"] {
			return nil, nil, true
		}
		conditions = append(conditions, "created_at >= ?")
		args = append(args, val)
	}
	if val := strings.TrimSpace(filters["created_at_before"]); val != "" {
		if !cols["created_at"] {
			return nil, nil, true
		}
		conditions = append(conditions, "created_at <= ?")
		args = append(args, val)
	}
	return conditions, args, false
}

func devRowCreatedAt(m map[string]interface{}) time.Time {
	v, ok := m["created_at"]
	if !ok || v == nil {
		return time.Time{}
	}
	var s string
	switch t := v.(type) {
	case time.Time:
		return t
	case string:
		s = t
	case []byte:
		s = string(t)
	default:
		s = fmt.Sprint(v)
	}
	for _, layout := range []string{time.RFC3339, time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02T15:04:05.999999999Z07:00"} {
		if tt, err := time.Parse(layout, s); err == nil {
			return tt
		}
	}
	return time.Time{}
}

func scanSQLRowsToMaps(rows *sql.Rows) ([]map[string]interface{}, error) {
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}
	var result []map[string]interface{}
	for rows.Next() {
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i := range columns {
			columnPointers[i] = &columns[i]
		}
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		rowMap := make(map[string]interface{})
		for i, colName := range cols {
			val := columnPointers[i].(*interface{})
			if val != nil && *val != nil {
				if b, ok := (*val).([]byte); ok {
					rowMap[colName] = string(b)
				} else {
					rowMap[colName] = *val
				}
			} else {
				rowMap[colName] = nil
			}
		}
		result = append(result, rowMap)
	}
	return result, rows.Err()
}

func (s *SQLiteStore) getAllTablesMergedData(limit, offset int, filters map[string]string) ([]map[string]interface{}, error) {
	tables, err := s.GetTables()
	if err != nil {
		return nil, err
	}
	var merged []map[string]interface{}
	for _, t := range tables {
		cols, err := s.tableColumnSet(t)
		if err != nil {
			continue
		}
		conds, args, skip := appendDevFilters(cols, t, filters)
		if skip {
			continue
		}
		whereClause := ""
		if len(conds) > 0 {
			whereClause = " WHERE " + strings.Join(conds, " AND ")
		}
		orderClause := ""
		if cols["created_at"] {
			orderClause = " ORDER BY created_at DESC"
		}
		q := fmt.Sprintf("SELECT * FROM %s%s%s LIMIT ? OFFSET ?", sqliteQuoteIdent(t), whereClause, orderClause)
		args = append(args, devAllMaxRowsPerTable, 0)
		rows, err := s.db.Query(q, args...)
		if err != nil {
			continue
		}
		batch, err := scanSQLRowsToMaps(rows)
		if err != nil {
			return nil, err
		}
		for _, row := range batch {
			row["_entity"] = t
			merged = append(merged, row)
		}
	}
	sort.SliceStable(merged, func(i, j int) bool {
		ti := devRowCreatedAt(merged[i])
		tj := devRowCreatedAt(merged[j])
		if ti.Equal(tj) {
			return false
		}
		if ti.IsZero() {
			return false
		}
		if tj.IsZero() {
			return true
		}
		return ti.After(tj)
	})
	if offset >= len(merged) {
		return []map[string]interface{}{}, nil
	}
	end := offset + limit
	if end > len(merged) {
		end = len(merged)
	}
	return merged[offset:end], nil
}

func (s *SQLiteStore) getAllTablesMergedCount(filters map[string]string) (int, error) {
	tables, err := s.GetTables()
	if err != nil {
		return 0, err
	}
	total := 0
	for _, t := range tables {
		cols, err := s.tableColumnSet(t)
		if err != nil {
			continue
		}
		conds, args, skip := appendDevFilters(cols, t, filters)
		if skip {
			continue
		}
		whereClause := ""
		if len(conds) > 0 {
			whereClause = " WHERE " + strings.Join(conds, " AND ")
		}
		q := fmt.Sprintf("SELECT COUNT(*) FROM %s%s", sqliteQuoteIdent(t), whereClause)
		var n int
		if err := s.db.QueryRow(q, args...).Scan(&n); err != nil {
			continue
		}
		if n > devAllMaxRowsPerTable {
			n = devAllMaxRowsPerTable
		}
		total += n
	}
	return total, nil
}

func (s *SQLiteStore) GetTableDataCount(tableName string, filters map[string]string) (int, error) {
	if strings.EqualFold(tableName, "all") {
		return s.getAllTablesMergedCount(filters)
	}
	cols, err := s.tableColumnSet(tableName)
	if err != nil {
		return 0, err
	}
	conds, args, skip := appendDevFilters(cols, tableName, filters)
	if skip {
		return 0, nil
	}
	whereClause := ""
	if len(conds) > 0 {
		whereClause = " WHERE " + strings.Join(conds, " AND ")
	}
	q := fmt.Sprintf("SELECT COUNT(*) FROM %s%s", sqliteQuoteIdent(tableName), whereClause)
	var n int
	if err := s.db.QueryRow(q, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("failed to count table data: %w", err)
	}
	return n, nil
}

func (s *SQLiteStore) GetTableData(tableName string, limit, offset int, filters map[string]string) ([]map[string]interface{}, error) {
	if strings.EqualFold(tableName, "all") {
		return s.getAllTablesMergedData(limit, offset, filters)
	}
	cols, err := s.tableColumnSet(tableName)
	if err != nil {
		return nil, err
	}
	conds, args, skip := appendDevFilters(cols, tableName, filters)
	if skip {
		return []map[string]interface{}{}, nil
	}
	whereClause := ""
	if len(conds) > 0 {
		whereClause = " WHERE " + strings.Join(conds, " AND ")
	}
	orderClause := ""
	if cols["created_at"] {
		orderClause = " ORDER BY created_at DESC"
	}
	q := fmt.Sprintf("SELECT * FROM %s%s%s LIMIT ? OFFSET ?", sqliteQuoteIdent(tableName), whereClause, orderClause)
	args = append(args, limit, offset)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query table data: %w", err)
	}
	return scanSQLRowsToMaps(rows)
}
