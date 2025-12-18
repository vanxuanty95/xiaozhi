package store

import (
	"time"
)

// ClientInfo Client authentication information structure
type ClientInfo struct {
	ClientID  string                 `json:"client_id"`
	Username  string                 `json:"username"`
	Password  string                 `json:"password"`
	IP        string                 `json:"ip"`
	DeviceID  string                 `json:"device_id"`
	CreatedAt time.Time              `json:"created_at"`
	ExpiresAt *time.Time             `json:"expires_at,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// AuthStore Authentication storage interface
type AuthStore interface {
	// StoreAuth Stores client authentication information
	StoreAuth(clientID, username, password string, metadata map[string]interface{}) error

	// ValidateAuth Validates client authentication information
	ValidateAuth(clientID, username, password string) (bool, *ClientInfo, error)

	// GetClientInfo Gets client information
	GetClientInfo(clientID string) (*ClientInfo, error)

	// RemoveAuth Removes client authentication information
	RemoveAuth(clientID string) error

	// ListClients Lists all client IDs
	ListClients() ([]string, error)

	// CleanupExpired Cleans up expired authentication
	CleanupExpired() error

	// Close Closes storage connection
	Close() error
}

// StoreConfig Storage configuration
type StoreConfig struct {
	Type     string                 `yaml:"type"`   // memory/file/redis
	Config   map[string]interface{} `yaml:"config"` // Specific storage configuration
	ExpiryHr int                    `yaml:"expiry"` // Expiration time (hours)
}
