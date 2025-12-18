package database

import (
	"fmt"
	"time"
	"xiaozhi-server-go/src/models"

	"gorm.io/gorm"
)

// ListTrustedContactsByUser retrieves all trusted contacts for a user.
func ListTrustedContactsByUser(tx *gorm.DB, userID uint) ([]models.TrustedContact, error) {
	var contacts []models.TrustedContact
	err := tx.Where("user_id = ?", userID).Order("id DESC").Find(&contacts).Error
	return contacts, err
}

// GetTrustedContactByIDAndUser retrieves a trusted contact by ID scoped to a user.
func GetTrustedContactByIDAndUser(tx *gorm.DB, id uint, userID uint) (*models.TrustedContact, error) {
	var contact models.TrustedContact
	err := tx.Where("id = ? AND user_id = ?", id, userID).First(&contact).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &contact, nil
}

// CreateTrustedContact creates a trusted contact for a user.
func CreateTrustedContact(tx *gorm.DB, contact *models.TrustedContact) error {
	if contact == nil {
		return fmt.Errorf("contact is nil")
	}
	now := time.Now()
	if contact.CreatedAt.IsZero() {
		contact.CreatedAt = now
	}
	contact.UpdatedAt = now
	return tx.Create(contact).Error
}

// UpdateTrustedContact updates an existing trusted contact (scoped to a user).
func UpdateTrustedContact(tx *gorm.DB, contact *models.TrustedContact, userID uint) error {
	if contact == nil {
		return fmt.Errorf("contact is nil")
	}
	contact.UserID = userID
	contact.UpdatedAt = time.Now()
	return tx.Model(&models.TrustedContact{}).
		Where("id = ? AND user_id = ?", contact.ID, userID).
		Updates(map[string]interface{}{
			"name":       contact.Name,
			"email":      contact.Email,
			"aliases":    contact.Aliases,
			"updated_at": contact.UpdatedAt,
		}).Error
}

// DeleteTrustedContact deletes a trusted contact by ID (scoped to a user).
func DeleteTrustedContact(tx *gorm.DB, id uint, userID uint) error {
	result := tx.Where("id = ? AND user_id = ?", id, userID).Delete(&models.TrustedContact{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("trusted contact not found")
	}
	return nil
}
