package database

import "time"

// User represents a user in the system
type User struct {
	ID        int64
	Username  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Credential represents a stored credential for a user
type Credential struct {
	ID          int64
	UserID      int64
	ServiceName string
	KeyID       string
	SecretData  []byte
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Service represents an available service in the system
type Service struct {
	ID          int64
	Name        string
	Description string
	Endpoint    string
	Active      bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
} 