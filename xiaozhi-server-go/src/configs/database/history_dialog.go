package database

import (
	"fmt"
	"time"
	"xiaozhi-server-go/src/models"

	"gorm.io/gorm"
)

// SaveAgentDialog saves Agent conversation (supports transaction)
func SaveAgentDialog(
	tx *gorm.DB,
	AgentID uint,
	userID uint,
	dialogStr string,
	conversationid string,
) error {
	// Check if conversation already exists
	var existingDialog models.AgentDialog
	err := tx.Where("agent_id = ? AND user_id = ? AND conversationid = ?", AgentID, userID, conversationid).
		First(&existingDialog).
		Error
	if err == nil {
		// If conversation already exists, update conversation content
		existingDialog.Dialog = dialogStr
		existingDialog.UpdatedAt = time.Now()
		if err := tx.Save(&existingDialog).Error; err != nil {
			return fmt.Errorf("Failed to update conversation: %v", err)
		}
		return nil
	}

	agentDialog := &models.AgentDialog{
		AgentID:        AgentID,
		UserID:         userID,
		Dialog:         dialogStr,
		Conversationid: conversationid,
		CreatedAt:      time.Now(),
	}
	if err := tx.Create(agentDialog).Error; err != nil {
		return fmt.Errorf("Failed to create conversation (agentID=%d, userID=%d, conversationID=%s): %v", AgentID, userID, conversationid, err)
	}
	return nil
}

func GetAgentDialogByConversationID(
	tx *gorm.DB,
	AgentID uint,
	conversationid string,
) (*models.AgentDialog, error) {
	var agentDialog models.AgentDialog
	err := tx.Where("agent_id = ? AND conversationid = ?", AgentID, conversationid).
		First(&agentDialog).
		Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("Conversation record does not exist")
		}
		return nil, fmt.Errorf("Failed to query conversation record: %v", err)
	}
	return &agentDialog, nil
}

// GetAgentDialogByConversationIDAndUser gets conversation by conversation ID with user ID check
func GetAgentDialogByConversationIDAndUser(
	tx *gorm.DB,
	AgentID uint,
	userID uint,
	conversationid string,
) (*models.AgentDialog, error) {
	var agentDialog models.AgentDialog
	err := tx.Where("agent_id = ? AND user_id = ? AND conversationid = ?", AgentID, userID, conversationid).
		First(&agentDialog).
		Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("Conversation record does not exist")
		}
		return nil, fmt.Errorf("Failed to query conversation record: %v", err)
	}
	return &agentDialog, nil
}

func GetAgentDialogByID(
	tx *gorm.DB,
	id uint,
) (*models.AgentDialog, error) {
	var agentDialog models.AgentDialog
	if err := tx.Where("id = ?", id).First(&agentDialog).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("Conversation record does not exist")
		}
		return nil, fmt.Errorf("Failed to query conversation record: %v", err)
	}
	return &agentDialog, nil
}

// GetAgentDialogByIDAndUser gets conversation by ID with user ID check
func GetAgentDialogByIDAndUser(
	tx *gorm.DB,
	id uint,
	userID uint,
) (*models.AgentDialog, error) {
	var agentDialog models.AgentDialog
	if err := tx.Where("id = ? AND user_id = ?", id, userID).First(&agentDialog).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("Conversation record does not exist")
		}
		return nil, fmt.Errorf("Failed to query conversation record: %v", err)
	}
	return &agentDialog, nil
}

func GetAgentDialogsWithoutDetailByID(
	tx *gorm.DB,
	AgentID uint,
) ([]models.AgentDialog, error) {
	var agentDialogs []models.AgentDialog
	err := tx.Where("agent_id = ?", AgentID).
		Order("created_at DESC").
		Find(&agentDialogs).
		Error
	if err != nil {
		return nil, fmt.Errorf("Failed to query conversation records: %v", err)
	}
	return agentDialogs, nil
}

// GetAgentDialogsWithoutDetailByIDAndUser gets conversation list filtered by agent ID and user ID
func GetAgentDialogsWithoutDetailByIDAndUser(
	tx *gorm.DB,
	AgentID uint,
	userID uint,
) ([]models.AgentDialog, error) {
	var agentDialogs []models.AgentDialog
	err := tx.Where("agent_id = ? AND user_id = ?", AgentID, userID).
		Order("created_at DESC").
		Find(&agentDialogs).
		Error
	if err != nil {
		return nil, fmt.Errorf("Failed to query conversation records: %v", err)
	}
	return agentDialogs, nil
}

func DeleteAgentDialogByID(
	tx *gorm.DB,
	id uint,
) error {
	var agentDialog models.AgentDialog
	if err := tx.Where("id = ?", id).First(&agentDialog).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("Conversation record does not exist")
		}
		return fmt.Errorf("Failed to query conversation record: %v", err)
	}
	if err := tx.Delete(&agentDialog).Error; err != nil {
		return fmt.Errorf("Failed to delete conversation record: %v", err)
	}
	return nil
}

// DeleteAgentDialogByIDAndUser deletes conversation by ID with user ID check
func DeleteAgentDialogByIDAndUser(
	tx *gorm.DB,
	id uint,
	userID uint,
) error {
	var agentDialog models.AgentDialog
	if err := tx.Where("id = ? AND user_id = ?", id, userID).First(&agentDialog).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("Conversation record does not exist")
		}
		return fmt.Errorf("Failed to query conversation record: %v", err)
	}
	if err := tx.Delete(&agentDialog).Error; err != nil {
		return fmt.Errorf("Failed to delete conversation record: %v", err)
	}
	return nil
}

func SaveAgentConversation(tx *gorm.DB, agentID uint, conversationID string) error {
	// Update Agent's Conversationid field and last conversation time
	return tx.Model(&models.Agent{}).
		Where("id = ?", agentID).
		Updates(map[string]interface{}{
			"conversationid":       conversationID,
			"last_conversation_at": time.Now(),
		}).Error
}

func ClearAgentConversation(tx *gorm.DB, agentID uint) error {
	// Clear Agent's Conversationid field
	return tx.Model(&models.Agent{}).Where("id = ?", agentID).Update("conversationid", "").Error
}

// GetAgentDialogsByDeviceID gets conversation list for a device (via its agent)
func GetAgentDialogsByDeviceID(tx *gorm.DB, deviceID string) ([]models.AgentDialog, error) {
	// First get device to find agent ID
	device, err := FindDeviceByID(tx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("Device not found: %v", err)
	}

	if device.AgentID == nil {
		return []models.AgentDialog{}, nil // No agent bound, return empty list
	}

	// Get conversations for the agent
	return GetAgentDialogsWithoutDetailByID(tx, *device.AgentID)
}

// GetAgentDialogsByDeviceIDAndUser gets conversation list for a device filtered by user ID
func GetAgentDialogsByDeviceIDAndUser(tx *gorm.DB, deviceID string, userID uint) ([]models.AgentDialog, error) {
	// First get device to find agent ID
	device, err := FindDeviceByID(tx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("Device not found: %v", err)
	}

	if device.AgentID == nil {
		return []models.AgentDialog{}, nil // No agent bound, return empty list
	}

	// Get conversations for the agent filtered by user ID
	return GetAgentDialogsWithoutDetailByIDAndUser(tx, *device.AgentID, userID)
}
