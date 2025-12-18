package webapi

import (
	"errors"
	"fmt"
	"xiaozhi-server-go/src/configs/database"

	"github.com/gin-gonic/gin"
)

// handleSystemProvidersGet get all Providers
// @Summary Get all Providers
// @Description Get all Provider information in the system
// @Tags Provider
// @Produce json
// @Success 200 {object} []interface{} "Provider list"
// @Router /admin/system/providers [get]
func (s *DefaultAdminService) handleSystemProvidersGet(c *gin.Context) {
	providers := database.GetAllProviders(database.AdminUserID)
	if len(providers) == 0 {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": "No providers found",
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"message": "Providers retrieved successfully",
		"data":    providers,
	})
}

// handleSystemProvidersType get Provider by type [Deprecated, use /user/providers/{type}]
// @Summary Get Provider by type
// @Description Get Provider information by type
// @Tags Provider
// @Produce json
// @Param type path string true "Provider type"
// @Success 200 {object} interface{} "Provider information"
// @Router /admin/system/providers/{type} [get]
func (s *DefaultAdminService) handleSystemProvidersType(c *gin.Context) {
	providerType := c.Param("type")
	if providerType == "" {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Provider type is required",
		})
		return
	}

	provider, err := database.GetProviderByType(providerType, database.AdminUserID)
	if err != nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": fmt.Sprintf("Provider not found for type: %s", providerType),
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"message": fmt.Sprintf("Provider for type %s retrieved successfully", providerType),
		"data":    provider,
	})
}

// handleSystemProvidersGetByName get Provider by type and name
// @Summary Get Provider by type and name
// @Description Get Provider information by type and name
// @Tags Provider
// @Produce json
// @Param type path string true "Provider type"
// @Param name path string true "Provider name"
// @Success 200 {object} interface{} "Provider information"
// @Router /admin/system/providers/{type}/{name} [get]
func (s *DefaultAdminService) handleSystemProvidersGetByName(c *gin.Context) {
	providerType := c.Param("type")
	name := c.Param("name")

	if providerType == "" || name == "" {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Provider type and name are required",
		})
		return
	}

	provider, err := database.GetProviderByName(providerType, name)
	if err != nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": fmt.Sprintf("Provider not found: %s/%s", providerType, name),
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"message": fmt.Sprintf("Provider %s/%s retrieved successfully", providerType, name),
		"data":    provider,
	})
}

// handleSystemProvidersCreate create Provider [Deprecated, use /user/providers/create]
// @Summary Create Provider
// @Description Create new Provider
// @Tags Provider
// @Accept json
// @Produce json
// @Param data body object true "Provider creation parameters"
// @Success 201 {object} map[string]interface{} "Creation result"
// @Router /user/providers/create [post]
func (s *DefaultAdminService) handleSystemProvidersCreate(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := database.GetUserByID(database.GetDB(), userID.(uint))
	if err != nil || user == nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": "User does not exist",
		})
		return
	}
	createUserID := user.ID
	if user.Role == "admin" {
		createUserID = 1
	}

	var requestData struct {
		Type string      `json:"type" binding:"required"`
		Name string      `json:"name" binding:"required"`
		Data interface{} `json:"data" binding:"required"`
	}

	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Check if a Provider with the same name already exists
	existingProvider, err := database.GetProviderByName(requestData.Type, requestData.Name)
	if err == nil && existingProvider != "" {
		c.JSON(409, gin.H{
			"status": "error",
			"message": fmt.Sprintf(
				"Provider with name '%s' already exists for type '%s'",
				requestData.Name,
				requestData.Type,
			),
			"error": "duplicate_provider_name",
		})
		return
	}

	s.logger.Info("Creating new provider: type=%s, name=%s", requestData.Type, requestData.Name)

	if err := database.CreateProvider(requestData.Type, requestData.Name, requestData.Data, createUserID); err != nil {
		c.JSON(500, gin.H{
			"status":  "error",
			"message": "Failed to create provider",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"status": "ok",
		"message": fmt.Sprintf(
			"Provider %s/%s created successfully",
			requestData.Type,
			requestData.Name,
		),
	})
}

// handleSystemProvidersUpdate update Provider [Deprecated, use /user/providers/{type}/{name}]
// @Summary Update Provider
// @Description Update Provider by type and name
// @Tags Provider
// @Accept json
// @Produce json
// @Param type path string true "Provider type"
// @Param name path string true "Provider name"
// @Param data body object true "Provider update parameters"
// @Success 200 {object} map[string]interface{} "Update result"
// @Router /admin/system/providers/{type}/{name} [put]
func (s *DefaultAdminService) handleSystemProvidersUpdate(c *gin.Context) {
	providerType := c.Param("type")
	name := c.Param("name")

	if providerType == "" || name == "" {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Provider type and name are required",
		})
		return
	}

	var requestData struct {
		Data interface{} `json:"data" binding:"required"`
	}

	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	s.logger.Info("Updating provider: type=%s, name=%s", providerType, name)

	if err := database.UpdateProvider(providerType, name, requestData.Data, database.AdminUserID); err != nil {
		c.JSON(500, gin.H{
			"status":  "error",
			"message": "Failed to update provider",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"message": fmt.Sprintf("Provider %s/%s updated successfully", providerType, name),
	})
}

// handleSystemProvidersDelete delete Provider [Deprecated, use /user/providers/{type}/{name}]
// @Summary Delete Provider
// @Description Delete Provider by type and name
// @Tags Provider
// @Produce json
// @Param type path string true "Provider type"
// @Param name path string true "Provider name"
// @Success 200 {object} map[string]interface{} "Deletion result"
// @Router /admin/system/providers/{type}/{name} [delete]
func (s *DefaultAdminService) handleSystemProvidersDelete(c *gin.Context) {
	providerType := c.Param("type")
	name := c.Param("name")

	if providerType == "" || name == "" {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Provider type and name are required",
		})
		return
	}

	s.logger.Info("Deleting provider: type=%s, name=%s", providerType, name)

	if err := database.DeleteProvider(providerType, name, database.AdminUserID); err != nil {
		c.JSON(500, gin.H{
			"status":  "error",
			"message": "Failed to delete provider",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"message": fmt.Sprintf("Provider %s/%s deleted successfully", providerType, name),
	})
}

//=============================================================================== user providers ==============

// handleUserProvidersType get Provider by type
// @Summary Get Provider by type
// @Description Get Provider information by type
// @Tags Provider
// @Produce json
// @Param type path string true "Provider type"
// @Success 200 {object} interface{} "Provider information"
// @Router /user/providers/{type} [get]
func (s *DefaultUserService) handleUserProvidersType(c *gin.Context) {
	userID, _ := c.Get("user_id")
	providerType := c.Param("type")
	if providerType == "" {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Provider type is required",
		})
		return
	}
	user, err := database.GetUserByID(database.GetDB(), userID.(uint))
	if err != nil || user == nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": "User does not exist",
		})
		return
	}

	provider, err := database.GetProviderByTypeInternal(providerType, userID.(uint), (user.Role != "admin"))
	if err != nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": fmt.Sprintf("Provider not found for type: %s", providerType),
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"message": fmt.Sprintf("Provider for type %s retrieved successfully", providerType),
		"data":    provider,
	})
}

// handleUserProvidersCreate user creates Provider
// @Summary User creates Provider
// @Description User creates new Provider, the created provider is private to the user and not visible to others. Only admin can create providers.
// @Tags Provider
// @Accept json
// @Produce json
// @Param data body object true "Provider creation parameters"
// @Success 201 {object} map[string]interface{} "Creation result"
// @Router /user/providers/create [post]
func (s *DefaultUserService) handleUserProvidersCreate(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := database.GetUserByID(database.GetDB(), userID.(uint))
	if err != nil || user == nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": "User does not exist",
		})
		return
	}
	// Only admin can create providers
	if user.Role != "admin" {
		c.JSON(403, gin.H{
			"status":  "error",
			"message": "Only admin can create providers",
		})
		return
	}
	createUserID := user.ID
	if user.Role == "admin" {
		createUserID = 1
	}

	var requestData struct {
		Type string      `json:"type" binding:"required"`
		Name string      `json:"name" binding:"required"`
		Data interface{} `json:"data" binding:"required"`
	}

	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Check if a Provider with the same name already exists
	existingProvider, err := database.GetProviderByName(requestData.Type, requestData.Name)
	if err == nil && existingProvider != "" {
		c.JSON(409, gin.H{
			"status": "error",
			"message": fmt.Sprintf(
				"Provider with name '%s' already exists for type '%s'",
				requestData.Name,
				requestData.Type,
			),
			"error": "duplicate_provider_name",
		})
		return
	}

	s.logger.Info("Creating new provider: type=%s, name=%s", requestData.Type, requestData.Name)

	if err := database.CreateProvider(requestData.Type, requestData.Name, requestData.Data, createUserID); err != nil {
		c.JSON(500, gin.H{
			"status":  "error",
			"message": "Failed to create provider",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"status": "ok",
		"message": fmt.Sprintf(
			"Provider %s/%s created successfully",
			requestData.Type,
			requestData.Name,
		),
	})
}

// handleUserProvidersDelete delete Provider
// @Summary Delete Provider
// @Description Delete Provider by type and name. Only admin can delete providers.
// @Tags Provider
// @Produce json
// @Param type path string true "Provider type"
// @Param name path string true "Provider name"
// @Success 200 {object} map[string]interface{} "Deletion result"
// @Router /user/providers/{type}/{name} [delete]
func (s *DefaultUserService) handleUserProvidersDelete(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := database.GetUserByID(database.GetDB(), userID.(uint))
	if err != nil || user == nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": "User does not exist",
		})
		return
	}
	// Only admin can delete providers
	if user.Role != "admin" {
		c.JSON(403, gin.H{
			"status":  "error",
			"message": "Only admin can delete providers",
		})
		return
	}

	providerType := c.Param("type")
	name := c.Param("name")

	if providerType == "" || name == "" {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Provider type and name are required",
		})
		return
	}
	deleteUserID := user.ID
	if user.Role == "admin" {
		deleteUserID = database.AdminUserID
	}

	if err := database.DeleteProvider(providerType, name, deleteUserID); err != nil {
		s.logger.Error("Failed to delete provider: %s/%s, error: %v", providerType, name, err)
		// Check if error indicates no permission
		if errors.Is(err, database.ErrNoPermission) {
			c.JSON(403, gin.H{
				"status":  "error",
				"message": "No permission to delete this Provider",
			})
			return
		}
		c.JSON(500, gin.H{
			"status":  "error",
			"message": "Failed to delete provider",
			"error":   err.Error(),
		})
		return
	}

	s.logger.Info("Deleting provider: type=%s, name=%s, user_id=%d, userName=%s, role=%s", providerType, name, user.ID, user.Username, user.Role)
	c.JSON(200, gin.H{
		"status":  "ok",
		"message": fmt.Sprintf("Provider %s/%s deleted successfully", providerType, name),
	})
}

// handleUserProvidersUpdate update Provider
// @Summary Update Provider
// @Description Update Provider by type and name. Only admin can update providers.
// @Tags Provider
// @Accept json
// @Produce json
// @Param type path string true "Provider type"
// @Param name path string true "Provider name"
// @Param data body object true "Provider update parameters"
// @Success 200 {object} map[string]interface{} "Update result"
// @Router /user/providers/{type}/{name} [put]
func (s *DefaultUserService) handleUserProvidersUpdate(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := database.GetUserByID(database.GetDB(), userID.(uint))
	if err != nil || user == nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": "User does not exist",
		})
		return
	}
	// Only admin can update providers
	if user.Role != "admin" {
		c.JSON(403, gin.H{
			"status":  "error",
			"message": "Only admin can update providers",
		})
		return
	}

	providerType := c.Param("type")
	name := c.Param("name")

	if providerType == "" || name == "" {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Provider type and name are required",
		})
		return
	}

	var requestData struct {
		Data interface{} `json:"data" binding:"required"`
	}

	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	updataUserID := user.ID
	if user.Role == "admin" {
		updataUserID = 1
	}

	s.logger.Info("Updating provider: type=%s, name=%s, user_id=%d", providerType, name, user.ID)

	if err := database.UpdateProvider(providerType, name, requestData.Data, updataUserID); err != nil {
		c.JSON(500, gin.H{
			"status":  "error",
			"message": "Failed to update provider",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"message": fmt.Sprintf("Provider %s/%s updated successfully", providerType, name),
	})
}
