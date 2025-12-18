package auth

import (
	"fmt"
	"sync"
	"time"
	"xiaozhi-server-go/src/core/auth/store"
	"xiaozhi-server-go/src/core/utils"
)

// AuthManager Authentication manager
type AuthManager struct {
	store         store.AuthStore
	cryptoManager CryptoManager
	logger        *utils.Logger
	mutex         sync.RWMutex
}

// NewAuthManager Creates authentication manager
func NewAuthManager(storeConfig *store.StoreConfig, logger *utils.Logger) (*AuthManager, error) {
	if storeConfig == nil {
		storeConfig = store.GetDefaultStoreConfig()
	}

	// Validate configuration
	if err := store.ValidateStoreConfig(storeConfig); err != nil {
		return nil, fmt.Errorf("Authentication storage configuration validation failed: %v", err)
	}

	// Create storage instance
	authStore, err := store.CreateAuthStore(storeConfig)
	if err != nil {
		return nil, fmt.Errorf("Failed to create authentication storage: %v", err)
	}

	// Create encryption manager
	cryptoManager := NewCryptoManager(logger, 24*time.Hour) // Key validity 24 hours

	manager := &AuthManager{
		store:         authStore,
		cryptoManager: cryptoManager,
		logger:        logger,
	}

	manager.logger.Info("[Authentication] [Manager] Initialized successfully", map[string]interface{}{
		"store_type": storeConfig.Type,
		"expiry_hr":  storeConfig.ExpiryHr,
	})

	return manager, nil
}

// RegisterClient Registers client authentication information
func (am *AuthManager) RegisterClient(
	clientID, username, password string,
	metadata map[string]interface{},
) error {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	if clientID == "" {
		return fmt.Errorf("Client ID cannot be empty")
	}

	// Store authentication information
	err := am.store.StoreAuth(clientID, username, password, metadata)
	if err != nil {
		am.logger.Error("Failed to register client authentication information", map[string]interface{}{
			"client_id": clientID,
			"error":     err.Error(),
		})
		return err
	}
	return nil
}

// AuthenticateClient Validates client authentication
func (am *AuthManager) AuthenticateClient(
	clientID, username, password string,
) (bool, *store.ClientInfo, error) {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	valid, clientInfo, err := am.store.ValidateAuth(clientID, username, password)
	if err != nil {
		am.logger.Error("Client authentication validation failed", map[string]interface{}{
			"client_id": clientID,
			"error":     err.Error(),
		})
		return false, nil, err
	}

	if !valid {
		am.logger.Debug("Client authentication failed", map[string]interface{}{
			"client_id": clientID,
			"username":  username,
		})
		return false, nil, nil
	}

	am.logger.Debug("Client authentication successful", map[string]interface{}{
		"client_id": clientID,
		"username":  username,
		"ip":        clientInfo.IP,
		"device_id": clientInfo.DeviceID,
	})

	return true, clientInfo, nil
}

// GetClientInfo Gets client information
func (am *AuthManager) GetClientInfo(clientID string) (*store.ClientInfo, error) {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	return am.store.GetClientInfo(clientID)
}

// RemoveClient Removes client authentication information
func (am *AuthManager) RemoveClient(clientID string) error {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	err := am.store.RemoveAuth(clientID)
	if err != nil {
		am.logger.Error("Failed to remove client authentication information", map[string]interface{}{
			"client_id": clientID,
			"error":     err.Error(),
		})
		return err
	}

	am.logger.Info("Client authentication information removed", map[string]interface{}{
		"client_id": clientID,
	})

	return nil
}

// ListClients Lists all authenticated clients
func (am *AuthManager) ListClients() ([]string, error) {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	return am.store.ListClients()
}

// CleanupExpired Cleans up expired authentication information
func (am *AuthManager) CleanupExpired() error {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	err := am.store.CleanupExpired()
	if err != nil {
		am.logger.Error("Failed to clean up expired authentication information", map[string]interface{}{
			"error": err.Error(),
		})
		return err
	}

	am.logger.Info("Expired authentication information cleaned up")
	return nil
}

// GetStats Gets authentication storage statistics
func (am *AuthManager) GetStats() map[string]interface{} {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	// Check if storage has statistics method
	if memStore, ok := am.store.(*store.MemoryAuthStore); ok {
		return memStore.GetStats()
	}

	// For other storage types, return basic information
	clients, _ := am.store.ListClients()
	return map[string]interface{}{
		"type":   "unknown",
		"active": len(clients),
	}
}

// Close Closes authentication manager
func (am *AuthManager) Close() error {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	if am.store != nil {
		err := am.store.Close()
		if err != nil {
			am.logger.Error("Failed to close authentication storage", map[string]interface{}{
				"error": err.Error(),
			})
			return err
		}
	}

	am.logger.Info("Authentication manager closed")
	return nil
}

// Encryption-related methods

// GenerateSessionKeys Generates session keys
func (am *AuthManager) GenerateSessionKeys(sessionID string) (*SessionKeys, error) {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	return am.cryptoManager.GenerateSessionKeys(sessionID)
}

// GetSessionKeys Gets session keys
func (am *AuthManager) GetSessionKeys(sessionID string) (*SessionKeys, error) {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	return am.cryptoManager.GetSessionKeys(sessionID)
}

// RevokeSessionKeys Revokes session keys
func (am *AuthManager) RevokeSessionKeys(sessionID string) error {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	return am.cryptoManager.RevokeSessionKeys(sessionID)
}

// CleanupExpiredKeys Cleans up expired keys
func (am *AuthManager) CleanupExpiredKeys() error {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	return am.cryptoManager.CleanupExpiredKeys()
}

// GetCryptoStats Gets encryption statistics
func (am *AuthManager) GetCryptoStats() map[string]interface{} {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	return am.cryptoManager.GetKeyStats()
}
