package webapi

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
	"xiaozhi-server-go/src/configs/database"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DeviceBindRequest device bind request body
// @Description Bind device to user (agent is optional and can be set later)
// @Tags Device
// @Accept json
// @Produce json
// @Param data body DeviceBindRequest true "Device bind parameters"
// @Success 200 {object} models.Device "Bind successful, returns device information"
// @Router /user/device/bind [post]
type DeviceBindRequest struct {
	AgentID  *uint `json:"agentID,omitempty"` // Optional: agent can be assigned later via edit
	AuthCode int   `json:"authCode"`
}

// DeviceUpdateRequest device update request body
// @Description Update device information
// @Tags Device
// @Accept json
// @Produce json
// @Param data body DeviceUpdateRequest true "Device update parameters"
// @Success 200 {object} models.Device "Updated device information"
// @Router /user/device/{id} [put]
type DeviceUpdateRequest struct {
	Online         *bool      `json:"online,omitempty"`
	AuthStatus     string     `json:"authStatus,omitempty"`
	LastActiveTime *time.Time `json:"lastActiveTime,omitempty"`
	AgentID        *uint      `json:"agent_id,omitempty"`
	Name           *string    `json:"name,omitempty"`
}

// handleDeviceList device list
// @Summary Get device list
// @Description Get all devices for current Agent
// @Tags Device
// @Produce json
// @Success 200 {object} []models.Device "Device list"
// @Router /user/device/list [get]
func (s *DefaultUserService) handleDeviceList(c *gin.Context) {
	// userID := c.GetUint("user_id")
	agentID := c.Param("id")
	id, err := strconv.Atoi(agentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agent id"})
		return
	}
	devices, err := database.ListDevicesByAgent(database.GetDB(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "data": devices})
}

// handleDeviceListByUser get all devices for current user
// @Summary Get all devices for current user
// @Description Get all devices for current user
// @Tags Device
// @Produce json
// @Success 200 {object} []models.Device "Device list"
// @Router /user/device/list [get]
func (s *DefaultUserService) handleDeviceListByUser(c *gin.Context) {
	userID := c.GetUint("user_id")
	WithTx(c, func(tx *gorm.DB) error {
		devices, err := database.ListDevicesByUser(tx, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return err
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": devices})
		return nil
	})
}

// handleDeviceGet device details
// @Summary Get device details
// @Description Get device information with specified ID
// @Tags Device
// @Produce json
// @Param id path int true "Device ID"
// @Success 200 {object} models.Device "Device information"
// @Router /user/device/{id} [get]
func (s *DefaultUserService) handleDeviceGet(c *gin.Context) {
	userID := c.GetUint("user_id")
	idStr := c.Param("id")

	device, err := database.FindDeviceByIDAndUser(database.GetDB(), idStr, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
		return
	}
	if device.UserID == nil || *device.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "data": device})
}

// handleDeviceUpdate device update
// @Summary Update device information
// @Description Update device information with specified ID
// @Tags Device
// @Accept json
// @Produce json
// @Param id path int true "Device ID"
// @Param data body DeviceUpdateRequest true "Device update parameters"
// @Success 200 {object} models.Device "Updated device information"
// @Router /user/device/{id} [put]
func (s *DefaultUserService) handleDeviceUpdate(c *gin.Context) {
	userID := c.GetUint("user_id")
	idStr := c.Param("id")
	var req DeviceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	device, err := database.FindDeviceByIDAndUser(database.GetDB(), idStr, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
		return
	}
	if req.Online != nil {
		device.Online = *req.Online
	}
	if req.AuthStatus != "" {
		device.AuthStatus = req.AuthStatus
	}
	if req.LastActiveTime != nil {
		device.LastActiveTimeV2 = *req.LastActiveTime
	}
	if req.AgentID != nil {
		// Verify agent exists and belongs to user
		_, err = database.GetAgentByIDAndUser(database.GetDB(), *req.AgentID, userID)
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "agent not found or does not belong to current user"})
			return
		}
		device.AgentID = req.AgentID
	}
	if req.Name != nil {
		device.Name = *req.Name
	}
	if err := database.UpdateDevice(database.GetDB(), device); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "data": device})
}

// handleDeviceConversations get conversations for a device
// @Summary Get conversations for a device
// @Description Get conversation list for specified device (via its agent)
// @Tags Device
// @Produce json
// @Param id path string true "Device ID"
// @Success 200 {object} []models.AgentDialog "Conversation list"
// @Router /user/device/{id}/conversations [get]
func (s *DefaultUserService) handleDeviceConversations(c *gin.Context) {
	userID := c.GetUint("user_id")
	idStr := c.Param("id")

	// Verify device belongs to user
	device, err := database.FindDeviceByIDAndUser(database.GetDB(), idStr, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
		return
	}
	if device.UserID == nil || *device.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	// Get conversations for device filtered by user ID
	WithTx(c, func(tx *gorm.DB) error {
		conversations, err := database.GetAgentDialogsByDeviceIDAndUser(tx, idStr, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return err
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": conversations})
		return nil
	})
}

// handleDeviceDelete device deletion
// @Summary Delete device
// @Description Delete specified device
// @Tags Device
// @Accept json
// @Produce json
// @Param data body object true "Device deletion parameters (deviceID)"
// @Success 200 {object} map[string]interface{} "Deletion result"
// @Router /user/device [delete]
func (s *DefaultUserService) handleDeviceDelete(c *gin.Context) {
	userID := c.GetUint("user_id")

	// Get json data from body
	var requestData struct {
		DeviceID string `json:"deviceID"`
	}
	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	deviceID := requestData.DeviceID
	s.logger.Info("handleDeviceDelete called with id: %s", deviceID)

	_, err := database.FindDeviceByIDAndUser(database.GetDB(), deviceID, userID)
	// Find device
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
		return
	}

	err = database.DeleteDevice(database.GetDB(), deviceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete device"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// handleDeviceBind binds device to user using AuthCode
// @Summary Bind device to user using authentication code
// @Description Bind device to current user and specified agent using the authentication code provided by the device
// @Tags Device
// @Accept json
// @Produce json
// @Param data body DeviceBindRequest true "Device bind parameters"
// @Success 200 {object} models.Device "Bind successful, returns device information"
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 404 {object} map[string]interface{} "Device not found"
// @Failure 403 {object} map[string]interface{} "Device already bound"
// @Router /user/device/bind [post]
func (s *DefaultUserService) handleDeviceBind(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req DeviceBindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.AuthCode == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "authCode is required"})
		return
	}

	WithTx(c, func(tx *gorm.DB) error {
		// Find device by AuthCode
		device, err := database.FindDeviceByAuthCode(tx, req.AuthCode)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "device not found with the provided auth code"})
				return err
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to find device: " + err.Error()})
			return err
		}

		// Check if device is already bound to another user
		if device.UserID != nil && *device.UserID != userID {
			c.JSON(http.StatusForbidden, gin.H{"error": "device is already bound to another user"})
			return fmt.Errorf("device already bound")
		}

		// If agent is provided, verify it belongs to user
		if req.AgentID != nil {
			agent, err := database.GetAgentByID(tx, *req.AgentID)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
				return err
			}
			if agent.UserID != userID {
				c.JSON(http.StatusForbidden, gin.H{"error": "agent does not belong to current user"})
				return fmt.Errorf("unauthorized agent access")
			}
			device.AgentID = req.AgentID
		}

		// Bind device to user (agent is optional)
		device.UserID = &userID
		device.AuthStatus = "bound"
		// Clear AuthCode after successful binding for security
		device.AuthCode = 0

		if err := database.UpdateDevice(tx, device); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to bind device: " + err.Error()})
			return err
		}

		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": device})
		return nil
	})
}

func (s *DefaultAdminService) handleDeviceDeleteAdmin(c *gin.Context) {
	// Get json data from body
	var requestData struct {
		DeviceID string `json:"deviceID"`
	}
	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	deviceID := requestData.DeviceID
	s.logger.Info("Admin handleDeviceDelete called with id: %s", deviceID)

	// Find device
	_, err := database.FindDeviceByID(database.GetDB(), deviceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
		return
	}
	err = database.DeleteDevice(database.GetDB(), deviceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete device"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
