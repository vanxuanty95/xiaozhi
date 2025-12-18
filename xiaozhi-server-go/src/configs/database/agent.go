package database

import (
	"fmt"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/models"

	"gorm.io/gorm"
)

// CreateAgent creates Agent (supports transaction)
func CreateAgent(tx *gorm.DB, agent *models.Agent) error {
	return tx.Create(agent).Error
}

func CreateDefaultAgent(tx *gorm.DB, userID uint) (*models.Agent, error) {
	agent := &models.Agent{
		Name:   "Default Agent",
		LLM:    configs.Cfg.SelectedModule["LLM"],
		Voice:  "zh_female_wanwanxiaohe_moon_bigtts",
		UserID: userID,
	}
	err := CreateAgent(tx, agent)
	if err != nil {
		return nil, fmt.Errorf("Failed to create default agent: %v", err)
	}
	return agent, nil
}

// ListAgentsByUser gets all user's Agents (supports transaction)
func ListAgentsByUser(tx *gorm.DB, userID uint) ([]models.Agent, error) {
	var agents []models.Agent
	err := tx.Where("user_id = ?", userID).Preload("Devices").Find(&agents).Error
	return agents, err
}

// GetAgentByID gets single Agent (supports transaction)
func GetAgentByID(tx *gorm.DB, id uint) (*models.Agent, error) {
	var agent models.Agent
	err := tx.Where("id = ?", id).First(&agent).Error
	if err != nil {
		return nil, err
	}
	return &agent, nil
}

// GetAgentByIDAndUser supports transaction
func GetAgentByIDAndUser(tx *gorm.DB, id uint, userID uint) (*models.Agent, error) {
	var agent models.Agent
	err := tx.Where("id = ? AND user_id = ?", id, userID).First(&agent).Error
	if err != nil {
		return nil, err
	}
	return &agent, nil
}

// UpdateAgent updates Agent (supports transaction)
func UpdateAgent(tx *gorm.DB, agent *models.Agent) error {
	return tx.Model(agent).Updates(agent).Error
}

// DeleteAgent deletes Agent (supports transaction)
func DeleteAgent(tx *gorm.DB, id uint, userID uint) error {
	// First set agent references in soft-deleted devices to null (compatible with historical data, avoid foreign key conflicts)
	if err := tx.Unscoped().Model(&models.Device{}).
		Where("agent_id = ? AND deleted_at IS NOT NULL", id).
		Update("agent_id", nil).Error; err != nil {
		return fmt.Errorf("Failed to clean agent references in soft-deleted devices: %v", err)
	}

	// Query if any devices are bound to this agent (default excludes soft-deleted records)
	var deviceCount int64
	err := tx.Model(&models.Device{}).Where("agent_id = ?", id).Count(&deviceCount).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("Agent does not exist or has been deleted")
		}
		dbLogger.Error("Failed to query Agent bound devices: %v", err)
		return fmt.Errorf("Operation failed, please contact administrator")
	}
	if deviceCount > 0 {
		return fmt.Errorf("Please unbind devices bound to the agent first")
	}
	// Delete agent
	result := tx.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Agent{})
	if result.Error != nil {
		return fmt.Errorf("Failed to delete agent: %v", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("Agent does not exist or has been deleted")
	}
	return nil
}
