package webapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type trustedContactDTO struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"userId"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Aliases   string    `json:"aliases"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func toTrustedContactDTO(c models.TrustedContact) trustedContactDTO {
	return trustedContactDTO{
		ID:        c.ID,
		UserID:    c.UserID,
		Name:      c.Name,
		Email:     c.Email,
		Aliases:   c.Aliases,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

// handleListTrustedContacts lists the current user's trusted contacts.
// @Summary List trusted contacts
// @Description List trusted contacts for the current user
// @Tags User
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /user/trusted-contacts [get]
func (s *DefaultUserService) handleListTrustedContacts(c *gin.Context) {
	userID := c.GetUint("user_id")
	contacts, err := database.ListTrustedContactsByUser(database.GetDB(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to list trusted contacts",
			"error":   err.Error(),
		})
		return
	}
	out := make([]trustedContactDTO, 0, len(contacts))
	for _, tc := range contacts {
		out = append(out, toTrustedContactDTO(tc))
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Trusted contacts retrieved successfully",
		"data":    out,
	})
}

type createTrustedContactRequest struct {
	Name    string `json:"name" binding:"required,min=1,max=255"`
	Email   string `json:"email" binding:"required,email"`
	Aliases string `json:"aliases" binding:"omitempty"`
}

// handleCreateTrustedContact creates a new trusted contact.
// @Summary Create trusted contact
// @Description Create a trusted contact for the current user
// @Tags User
// @Accept json
// @Produce json
// @Param data body createTrustedContactRequest true "Trusted contact"
// @Success 200 {object} map[string]interface{}
// @Router /user/trusted-contacts [post]
func (s *DefaultUserService) handleCreateTrustedContact(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req createTrustedContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Request parameter error",
			"error":   err.Error(),
		})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.Aliases = strings.TrimSpace(req.Aliases)

	WithTx(c, func(tx *gorm.DB) error {
		tc := &models.TrustedContact{
			UserID:  userID,
			Name:    req.Name,
			Email:   req.Email,
			Aliases: req.Aliases,
		}
		if err := database.CreateTrustedContact(tx, tc); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Failed to create trusted contact",
				"error":   err.Error(),
			})
			return err
		}
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Trusted contact created successfully",
			"data":    toTrustedContactDTO(*tc),
		})
		return nil
	})
}

type updateTrustedContactRequest struct {
	Name    string `json:"name" binding:"required,min=1,max=255"`
	Email   string `json:"email" binding:"required,email"`
	Aliases string `json:"aliases" binding:"omitempty"`
}

// handleUpdateTrustedContact updates an existing trusted contact.
// @Summary Update trusted contact
// @Description Update a trusted contact for the current user
// @Tags User
// @Accept json
// @Produce json
// @Param id path int true "Trusted contact ID"
// @Param data body updateTrustedContactRequest true "Trusted contact"
// @Success 200 {object} map[string]interface{}
// @Router /user/trusted-contacts/{id} [put]
func (s *DefaultUserService) handleUpdateTrustedContact(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid trusted contact id",
		})
		return
	}
	var req updateTrustedContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Request parameter error",
			"error":   err.Error(),
		})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.Aliases = strings.TrimSpace(req.Aliases)

	WithTx(c, func(tx *gorm.DB) error {
		existing, err := database.GetTrustedContactByIDAndUser(tx, uint(id), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Failed to load trusted contact",
				"error":   err.Error(),
			})
			return err
		}
		if existing == nil {
			c.JSON(http.StatusNotFound, gin.H{
				"status":  "error",
				"message": "Trusted contact not found",
			})
			return gorm.ErrRecordNotFound
		}

		existing.Name = req.Name
		existing.Email = req.Email
		existing.Aliases = req.Aliases
		if err := database.UpdateTrustedContact(tx, existing, userID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Failed to update trusted contact",
				"error":   err.Error(),
			})
			return err
		}

		updated, _ := database.GetTrustedContactByIDAndUser(tx, uint(id), userID)
		if updated == nil {
			updated = existing
		}
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Trusted contact updated successfully",
			"data":    toTrustedContactDTO(*updated),
		})
		return nil
	})
}

// handleDeleteTrustedContact deletes a trusted contact.
// @Summary Delete trusted contact
// @Description Delete a trusted contact for the current user
// @Tags User
// @Produce json
// @Param id path int true "Trusted contact ID"
// @Success 200 {object} map[string]interface{}
// @Router /user/trusted-contacts/{id} [delete]
func (s *DefaultUserService) handleDeleteTrustedContact(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid trusted contact id",
		})
		return
	}
	WithTx(c, func(tx *gorm.DB) error {
		if err := database.DeleteTrustedContact(tx, uint(id), userID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Failed to delete trusted contact",
				"error":   err.Error(),
			})
			return err
		}
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Trusted contact deleted successfully",
		})
		return nil
	})
}
