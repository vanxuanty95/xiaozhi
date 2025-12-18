package webapi

// Common transaction wrapper function
import (
	"net/http"
	"xiaozhi-server-go/src/configs/database"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// WithTx wrapper function, executes transaction operations
// c: gin.Context, fn: func(tx *gorm.DB) error
func WithTx(c *gin.Context, fn func(tx *gorm.DB) error) {
	tx := database.GetTxDB()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction abnormally interrupted"})
		}
	}()
	if err := fn(tx); err != nil {
		tx.Rollback()
		return
	}
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction commit failed: " + err.Error()})
		return
	}
}

// WithTxNoContext transaction wrapper function without context
func WithTxNoContext(fn func(tx *gorm.DB) error) error {
	tx := database.GetTxDB()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return err
	}
	return nil
}
