package database

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"time"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/models"

	"gorm.io/gorm"
)

var (
	AdminUserID uint = 1
)

func InitAdminUser(db *gorm.DB, config *configs.Config) error {
	var count int64
	// Check if admin user already exists
	if err := db.Model(&models.User{}).Where("role = ?", "admin").Count(&count).Error; err != nil {
		// Query failed
		return err
	}
	if count > 0 {
		// Admin user already exists, no need to initialize
		return nil
	}

	password := "123456" // Default admin password
	hash := md5.Sum([]byte(password + "xiaozhi_salt"))
	pwd := hex.EncodeToString(hash[:])
	// Create admin user
	adminUser := &models.User{
		ID:        AdminUserID,
		Username:  "admin",
		Email:     "",
		Password:  pwd, // Use default admin password
		Role:      "admin",
		Status:    1, // Default enabled status
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := db.Create(adminUser).Error; err != nil {
		// Creation failed
		return err
	}
	fmt.Println("Admin user initialized successfully admin:123456, please change password promptly")

	return nil
}

// GetUserByUsername gets user by username
func GetUserByUsername(tx *gorm.DB, username string) (*models.User, error) {
	var user models.User
	err := tx.Where("username = ?", username).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetUserByID gets user by ID
func GetUserByID(tx *gorm.DB, userID uint) (*models.User, error) {
	var user models.User
	err := tx.Where("id = ?", userID).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// UpdateUserLastLogin updates user's last login time
func UpdateUserLastLogin(tx *gorm.DB, userID uint) error {
	err := tx.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"updated_at": time.Now(),
		}).Error
	return err
}

// UpdateUserEmail updates user profile
func UpdateUserEmail(tx *gorm.DB, userID uint, email string) error {
	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}
	// Check if email already exists
	var existingUser models.User
	tx.Where("email = ?", email).First(&existingUser)
	if existingUser.ID != 0 && existingUser.ID != userID {
		return fmt.Errorf("Email already used by another user")
	}

	if email != "" {
		updates["email"] = email
	}
	err := tx.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(updates).Error
	return err
}

func UpdateUserName(tx *gorm.DB, userID uint, username string) error {
	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}
	// Check if username already exists
	var existingUser models.User
	tx.Where("username = ?", username).First(&existingUser)
	if existingUser.ID != 0 && existingUser.ID != userID {
		return fmt.Errorf("Username already used by another user")
	}

	if username != "" {
		updates["username"] = username
	}
	err := tx.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(updates).Error
	return err
}

func UpdateUserNickname(tx *gorm.DB, userID uint, nickname string) error {
	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}
	if nickname != "" {
		updates["nickname"] = nickname
	}
	err := tx.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(updates).Error
	return err
}

func UpdateUserHeadImg(tx *gorm.DB, userID uint, headImg string) error {
	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}
	if headImg != "" {
		updates["head_img"] = headImg
	}
	err := tx.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(updates).Error
	return err
}

// UpdateUserPassword updates user password
func UpdateUserPassword(tx *gorm.DB, userID uint, hashedPassword string) error {
	err := tx.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"password":   hashedPassword,
			"updated_at": time.Now(),
		}).Error
	return err
}

// GetSystemSummary
func GetSystemSummary(tx *gorm.DB) (map[string]interface{}, error) {
	// Get ServerStatus
	status, err := GetServerStatus()
	if err != nil {
		return nil, err
	}
	cpuUsage := status.CPUUsage
	memoryUsage := status.MemoryUsage

	// Total number of agents
	var agentCount int64
	if err := tx.Model(&models.Agent{}).Count(&agentCount).Error; err != nil {
		return nil, err
	}

	summary := map[string]interface{}{
		"total_agents": agentCount,
		"cpu_usage":    cpuUsage,
		"memory_usage": memoryUsage,
	}
	return summary, nil
}
