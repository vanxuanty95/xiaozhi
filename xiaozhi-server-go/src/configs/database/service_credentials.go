package database

import (
	"encoding/json"
	"fmt"
	"xiaozhi-server-go/src/models"

	"gorm.io/gorm"
)

// GetServiceCredentialByUserAndService retrieves a service credential for a specific user and service
func GetServiceCredentialByUserAndService(db *gorm.DB, userID uint, serviceID string) (*models.ServiceCredential, error) {
	var credential models.ServiceCredential
	err := db.Where("user_id = ? AND service_id = ?", userID, serviceID).First(&credential).Error
	if err != nil {
		return nil, err
	}
	return &credential, nil
}

// ListServiceCredentialsByUser retrieves all service credentials for a user
func ListServiceCredentialsByUser(db *gorm.DB, userID uint) ([]models.ServiceCredential, error) {
	var credentials []models.ServiceCredential
	err := db.Where("user_id = ?", userID).Find(&credentials).Error
	return credentials, err
}

// CreateServiceCredential creates a new service credential
func CreateServiceCredential(db *gorm.DB, credential *models.ServiceCredential) error {
	return db.Create(credential).Error
}

// UpdateServiceCredential updates an existing service credential
func UpdateServiceCredential(db *gorm.DB, credential *models.ServiceCredential) error {
	return db.Save(credential).Error
}

// UpsertServiceCredential creates or updates a service credential
func UpsertServiceCredential(db *gorm.DB, userID uint, serviceID string, serviceType string, credentialsJSON string) error {
	var credential models.ServiceCredential
	err := db.Where("user_id = ? AND service_id = ?", userID, serviceID).First(&credential).Error

	if err == gorm.ErrRecordNotFound {
		// Create new
		credential = models.ServiceCredential{
			UserID:      userID,
			ServiceID:   serviceID,
			ServiceType: serviceType,
			Credentials: credentialsJSON,
		}
		return db.Create(&credential).Error
	} else if err != nil {
		return err
	}

	// Update existing
	credential.ServiceType = serviceType
	credential.Credentials = credentialsJSON
	return db.Save(&credential).Error
}

// DeleteServiceCredential deletes a service credential
func DeleteServiceCredential(db *gorm.DB, userID uint, serviceID string) error {
	return db.Where("user_id = ? AND service_id = ?", userID, serviceID).Delete(&models.ServiceCredential{}).Error
}

// GetServiceCredentialByID retrieves a service credential by ID
func GetServiceCredentialByID(db *gorm.DB, id uint) (*models.ServiceCredential, error) {
	var credential models.ServiceCredential
	err := db.First(&credential, id).Error
	if err != nil {
		return nil, err
	}
	return &credential, nil
}

// ParseEmailCredentials parses email credentials from JSON string
func ParseEmailCredentials(credentialsJSON string) (map[string]string, error) {
	var creds map[string]string
	if err := json.Unmarshal([]byte(credentialsJSON), &creds); err != nil {
		return nil, fmt.Errorf("failed to parse email credentials: %w", err)
	}
	return creds, nil
}

// ParseHomeAssistantCredentials parses Home Assistant credentials from JSON string
func ParseHomeAssistantCredentials(credentialsJSON string) (map[string]string, error) {
	var creds map[string]string
	if err := json.Unmarshal([]byte(credentialsJSON), &creds); err != nil {
		return nil, fmt.Errorf("failed to parse Home Assistant credentials: %w", err)
	}
	return creds, nil
}
