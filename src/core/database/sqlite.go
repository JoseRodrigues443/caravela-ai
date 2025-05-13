package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/JoseRodrigues443/caravela-ai/src/core/crypto"
)

// SQLiteStore implements the DataStore interface using SQLite
type SQLiteStore struct {
	db        *sql.DB
	encryptor *crypto.Encryptor
}

// NewSQLiteStore creates a new SQLite data store
func NewSQLiteStore(dbPath string, masterPassword string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", dbPath)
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

	store := &SQLiteStore{
		db:        db,
		encryptor: encryptor,
	}
	if err := store.initialize(); err != nil {
		return nil, err
	}

	return store, nil
}

// Close closes the database connection
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// initialize creates the necessary tables if they don't exist
func (s *SQLiteStore) initialize() error {
	// Create users table
	_, err := s.db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		email TEXT UNIQUE NOT NULL,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	// Create credentials table
	_, err = s.db.Exec(`
	CREATE TABLE IF NOT EXISTS credentials (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		service_name TEXT NOT NULL,
		key_id TEXT NOT NULL,
		secret_data BLOB NOT NULL,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		UNIQUE (user_id, service_name)
	)`)
	if err != nil {
		return fmt.Errorf("failed to create credentials table: %w", err)
	}

	// Create services table
	_, err = s.db.Exec(`
	CREATE TABLE IF NOT EXISTS services (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL,
		description TEXT NOT NULL,
		endpoint TEXT NOT NULL,
		active BOOLEAN NOT NULL DEFAULT 1,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("failed to create services table: %w", err)
	}

	return nil
}

// User operations
func (s *SQLiteStore) GetUserByID(id int64) (*User, error) {
	query := `SELECT id, username, email, created_at, updated_at FROM users WHERE id = ?`
	row := s.db.QueryRow(query, id)

	var user User
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (s *SQLiteStore) GetUserByUsername(username string) (*User, error) {
	query := `SELECT id, username, email, created_at, updated_at FROM users WHERE username = ?`
	row := s.db.QueryRow(query, username)

	var user User
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (s *SQLiteStore) CreateUser(user *User) error {
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	query := `INSERT INTO users (username, email, created_at, updated_at) VALUES (?, ?, ?, ?)`
	result, err := s.db.Exec(query, user.Username, user.Email, user.CreatedAt, user.UpdatedAt)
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

func (s *SQLiteStore) UpdateUser(user *User) error {
	user.UpdatedAt = time.Now()

	query := `UPDATE users SET username = ?, email = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.Exec(query, user.Username, user.Email, user.UpdatedAt, user.ID)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (s *SQLiteStore) DeleteUser(id int64) error {
	query := `DELETE FROM users WHERE id = ?`
	_, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

// Credential operations
func (s *SQLiteStore) GetCredentialsByUserID(userID int64) ([]Credential, error) {
	query := `SELECT id, user_id, service_name, key_id, secret_data, created_at, updated_at 
				FROM credentials WHERE user_id = ?`
	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get credentials: %w", err)
	}
	defer rows.Close()

	var credentials []Credential
	for rows.Next() {
		var cred Credential
		var encryptedData string
		err := rows.Scan(
			&cred.ID, &cred.UserID, &cred.ServiceName,
			&cred.KeyID, &encryptedData, &cred.CreatedAt, &cred.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan credential row: %w", err)
		}

		// Decrypt the secret data
		decryptedData, err := s.encryptor.DecryptString(encryptedData)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt credential data: %w", err)
		}
		cred.SecretData = []byte(decryptedData)

		credentials = append(credentials, cred)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating credential rows: %w", err)
	}

	return credentials, nil
}

func (s *SQLiteStore) GetCredentialByID(id int64) (*Credential, error) {
	query := `SELECT id, user_id, service_name, key_id, secret_data, created_at, updated_at 
				FROM credentials WHERE id = ?`
	row := s.db.QueryRow(query, id)

	var cred Credential
	var encryptedData string
	err := row.Scan(
		&cred.ID, &cred.UserID, &cred.ServiceName,
		&cred.KeyID, &encryptedData, &cred.CreatedAt, &cred.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Credential not found
		}
		return nil, fmt.Errorf("failed to get credential: %w", err)
	}

	// Decrypt the secret data
	decryptedData, err := s.encryptor.DecryptString(encryptedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt credential data: %w", err)
	}
	cred.SecretData = []byte(decryptedData)

	return &cred, nil
}

func (s *SQLiteStore) CreateCredential(cred *Credential) error {
	now := time.Now()
	cred.CreatedAt = now
	cred.UpdatedAt = now

	// Encrypt the secret data
	encryptedData, err := s.encryptor.EncryptString(string(cred.SecretData))
	if err != nil {
		return fmt.Errorf("failed to encrypt credential data: %w", err)
	}

	query := `INSERT INTO credentials (user_id, service_name, key_id, secret_data, created_at, updated_at) 
				VALUES (?, ?, ?, ?, ?, ?)`
	result, err := s.db.Exec(
		query,
		cred.UserID, cred.ServiceName, cred.KeyID, encryptedData, cred.CreatedAt, cred.UpdatedAt,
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

	// Encrypt the secret data
	encryptedData, err := s.encryptor.EncryptString(string(cred.SecretData))
	if err != nil {
		return fmt.Errorf("failed to encrypt credential data: %w", err)
	}

	query := `UPDATE credentials SET service_name = ?, key_id = ?, secret_data = ?, updated_at = ? WHERE id = ?`
	_, err = s.db.Exec(
		query,
		cred.ServiceName, cred.KeyID, encryptedData, cred.UpdatedAt, cred.ID,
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

// Service operations
func (s *SQLiteStore) GetServices() ([]Service, error) {
	query := `SELECT id, name, description, endpoint, active, created_at, updated_at FROM services`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get services: %w", err)
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var service Service
		err := rows.Scan(
			&service.ID, &service.Name, &service.Description,
			&service.Endpoint, &service.Active, &service.CreatedAt, &service.UpdatedAt,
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
	query := `SELECT id, name, description, endpoint, active, created_at, updated_at FROM services WHERE id = ?`
	row := s.db.QueryRow(query, id)

	var service Service
	err := row.Scan(
		&service.ID, &service.Name, &service.Description,
		&service.Endpoint, &service.Active, &service.CreatedAt, &service.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Service not found
		}
		return nil, fmt.Errorf("failed to get service: %w", err)
	}

	return &service, nil
}
