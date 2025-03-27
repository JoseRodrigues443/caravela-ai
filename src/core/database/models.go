package database

import (
	"time"
)

// User represents a user in the system
type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Credential represents stored credentials for external services
type Credential struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	ServiceName string    `json:"service_name"`
	KeyID       string    `json:"key_id"`
	SecretData  []byte    `json:"secret_data"` // Encrypted data
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Service represents an external service configuration
type Service struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Endpoint    string    `json:"endpoint"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// DataStore defines the interface for database operations
type DataStore interface {
	// User operations
	GetUserByID(id int64) (*User, error)
	GetUserByUsername(username string) (*User, error)
	CreateUser(user *User) error
	UpdateUser(user *User) error
	DeleteUser(id int64) error

	// Credential operations
	GetCredentialsByUserID(userID int64) ([]Credential, error)
	GetCredentialByID(id int64) (*Credential, error)
	CreateCredential(cred *Credential) error
	UpdateCredential(cred *Credential) error
	DeleteCredential(id int64) error

	// Service operations
	GetServices() ([]Service, error)
	GetServiceByID(id int64) (*Service, error)
	GetServiceByName(name string) (*Service, error)
	CreateService(service *Service) error
	UpdateService(service *Service) error
	DeleteService(id int64) error
}