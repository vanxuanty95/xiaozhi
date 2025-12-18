package database

import (
	"time"
	"xiaozhi-server-go/src/models"

	"gorm.io/gorm"
)

// FindDeviceByID supports transaction
func FindDeviceByID(tx *gorm.DB, id string) (*models.Device, error) {
	var device models.Device
	if err := tx.Where("device_id = ?", id).First(&device).Error; err != nil {
		return nil, err
	}
	return &device, nil
}

func FindDeletedDeviceByID(tx *gorm.DB, id string) (*models.Device, error) {
	var device models.Device
	if err := tx.Unscoped().Where("device_id = ?", id).First(&device).Error; err != nil {
		return nil, err
	}
	return &device, nil
}

// HardDeleteDevice hard deletes device
func HardDeleteDevice(tx *gorm.DB, id string) error {
	if err := tx.Unscoped().Where("device_id = ?", id).Delete(&models.Device{}).Error; err != nil {
		return err
	}
	return nil
}

// FindDeviceByIDAndUser supports transaction
func FindDeviceByIDAndUser(tx *gorm.DB, id string, userID uint) (*models.Device, error) {
	var device models.Device
	if err := tx.Where("device_id = ? AND user_id = ?", id, userID).First(&device).Error; err != nil {
		return nil, err
	}
	return &device, nil
}

// ListDevicesByAgent supports transaction
func ListDevicesByAgent(tx *gorm.DB, agentID uint) ([]models.Device, error) {
	var devices []models.Device
	if err := tx.Where("agent_id = ?", agentID).Find(&devices).Error; err != nil {
		return nil, err
	}
	return devices, nil
}

// ListDevicesByUser supports transaction
func ListDevicesByUser(tx *gorm.DB, userID uint) ([]models.Device, error) {
	var devices []models.Device
	if err := tx.Where("user_id = ?", userID).Find(&devices).Error; err != nil {
		return nil, err
	}
	return devices, nil
}

// AddDevice supports transaction
func AddDevice(tx *gorm.DB, device *models.Device) error {
	if err := tx.Create(device).Error; err != nil {
		return err
	}
	return nil
}

// UpdateDevice supports transaction
func UpdateDevice(tx *gorm.DB, device *models.Device) error {
	if err := tx.Save(device).Error; err != nil {
		return err
	}
	return nil
}

func DeleteDevice(tx *gorm.DB, deviceID string) error {
	// First set device record's agent_id to NULL (avoid still referencing agent after soft delete)
	if err := tx.Model(&models.Device{}).Where("device_id = ?", deviceID).Update("agent_id", nil).Error; err != nil {
		return err
	}
	// Soft delete device
	if err := tx.Where("device_id = ?", deviceID).Delete(&models.Device{}).Error; err != nil {
		return err
	}
	return nil
}

func UpdateDeviceConversationID(tx *gorm.DB, deviceID string, conversationID string) error {
	// Update device's conversation ID, also update last_active_time_v2
	updates := map[string]interface{}{
		"conversationid":      conversationID,
		"last_active_time_v2": time.Now(),
	}
	return tx.Model(&models.Device{}).Where("device_id = ?", deviceID).
		UpdateColumns(updates).Error
}

// UpdateDeviceOnlineStatus updates device online flag and bumps last_active_time_v2.
// Returns nil even if no rows were affected (e.g. unknown deviceID).
func UpdateDeviceOnlineStatus(tx *gorm.DB, deviceID string, online bool) error {
	updates := map[string]interface{}{
		"online":              online,
		"last_active_time_v2": time.Now(),
	}
	return tx.Model(&models.Device{}).Where("device_id = ?", deviceID).Updates(updates).Error
}

// FindDeviceByAuthCode finds device by authentication code
func FindDeviceByAuthCode(tx *gorm.DB, authCode int) (*models.Device, error) {
	var device models.Device
	if err := tx.Where("auth_code = ?", authCode).First(&device).Error; err != nil {
		return nil, err
	}
	return &device, nil
}
