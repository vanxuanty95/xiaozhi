package webapi

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"os"
	"time"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/core/utils"
	"xiaozhi-server-go/src/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DefaultUserService struct {
	logger *utils.Logger
	config *configs.Config
}

// NewDefaultUserService constructor
func NewDefaultUserService(
	config *configs.Config,
	logger *utils.Logger,
) (*DefaultUserService, error) {
	service := &DefaultUserService{
		logger: logger,
		config: config,
	}
	return service, nil
}

// Start implements user service interface, registers all user-related routes
func (s *DefaultUserService) Start(
	ctx context.Context,
	engine *gin.Engine,
	apiGroup *gin.RouterGroup,
) error {
	apiGroup.POST("/user/login", s.handleLogin)
	apiGroup.POST("/user/register", s.handleRegister)
	apiGroup.POST("/user/logout", s.handleLogout)
	// Gmail OAuth callback must be public (no AuthMiddleware).
	apiGroup.GET("/user/gmail/oauth/callback", s.handleGmailOAuthCallback)

	// User interfaces requiring authentication
	authGroup := apiGroup.Group("/user")
	authGroup.Use(AuthMiddleware())
	{
		authGroup.GET("/profile", s.handleGetProfile)
		authGroup.PUT("/profile", s.handleUpdateProfile)
		authGroup.POST("/change-password", s.handleChangePassword)

		authGroup.GET("/summary", s.handleSystemSummary) // Get user summary information

		// Trusted contacts (user allow-list for actions like sending email)
		authGroup.GET("/trusted-contacts", s.handleListTrustedContacts)
		authGroup.POST("/trusted-contacts", s.handleCreateTrustedContact)
		authGroup.PUT("/trusted-contacts/:id", s.handleUpdateTrustedContact)
		authGroup.DELETE("/trusted-contacts/:id", s.handleDeleteTrustedContact)

		// Gmail OAuth2 (user-level)
		authGroup.GET("/gmail/oauth/authorize-url", s.handleGmailOAuthAuthorizeURL)
		authGroup.GET("/gmail/oauth/status", s.handleGmailOAuthStatus)
		authGroup.POST("/gmail/oauth/disconnect", s.handleGmailOAuthDisconnect)

		authGroup.POST("/agent/create", s.handleAgentCreate)
		authGroup.GET("/agent/list", s.handleAgentList)
		authGroup.GET("/agent/:id", s.handleAgentGet)
		authGroup.PUT("/agent/:id", s.handleAgentUpdate)
		authGroup.DELETE("/agent/:id", s.handleAgentDelete)
		authGroup.GET("/agent/available-tools", s.handleGetAvailableTools)

		authGroup.POST("/agent/history_dialog_list/:id", s.handleAgentHistoryDialogList)
		authGroup.GET("/agent/history_dialog/:dialog_id", s.handleAgentGetHistoryDialog)
		authGroup.DELETE("/agent/history_dialog/:dialog_id", s.handleAgentDeleteHistoryDialog)

		authGroup.GET("/device/list/:id", s.handleDeviceList)
		authGroup.GET("/device/list", s.handleDeviceListByUser)
		authGroup.GET("/device/:id", s.handleDeviceGet)
		authGroup.GET("/device/:id/conversations", s.handleDeviceConversations)
		authGroup.PUT("/device/:id", s.handleDeviceUpdate)
		authGroup.DELETE("/device", s.handleDeviceDelete)
		authGroup.POST("/device/bind", s.handleDeviceBind)

		// Serve conversation audio files
		authGroup.GET("/conversations/*filepath", s.handleConversationAudio)

		// providers
		authGroup.GET("/providers/:type", s.handleUserProvidersType)
		authGroup.POST("/providers/create", s.handleUserProvidersCreate)
		///user/providers/{type}/{name} [delete]
		authGroup.DELETE("/providers/:type/:name", s.handleUserProvidersDelete)
		///user/providers/{type}/{name} [put]
		authGroup.PUT("/providers/:type/:name", s.handleUserProvidersUpdate)
	}

	s.logger.Info("User HTTP service routes registered successfully")
	return nil
}

func (s *DefaultUserService) handleSystemSummary(c *gin.Context) {
	// Get user summary information
	userID, _ := c.Get("user_id")
	user, err := database.GetUserByID(database.GetDB(), userID.(uint))
	if err != nil || user == nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": "User does not exist",
		})
		return
	}

	// Get system summary - filter by user role
	var totalUsers, totalAgents, totalDevices, onlineDevices int64
	var sessionDevices int

	if user.Role == "admin" {
		// Admin sees all data
		data, _ := database.GetSystemSummary(database.GetDB())
		database.GetDB().Model(&models.User{}).Count(&totalUsers)
		totalAgents = data["total_agents"].(int64)
		database.GetDB().Model(&models.Device{}).Count(&totalDevices)
		database.GetDB().Model(&models.Device{}).Where("online = ?", true).Count(&onlineDevices)
		status, _ := database.GetServerStatus()
		if status != nil {
			sessionDevices = status.OnlineSessionNum
		}
	} else {
		// Regular users see only their own data
		totalUsers = 1 // Only themselves
		agents, _ := database.ListAgentsByUser(database.GetDB(), userID.(uint))
		totalAgents = int64(len(agents))
		devices, _ := database.ListDevicesByUser(database.GetDB(), userID.(uint))
		totalDevices = int64(len(devices))
		onlineDevices = 0
		for _, device := range devices {
			if device.Online {
				onlineDevices++
			}
		}
		// Session devices for user - count their own devices that are in session
		sessionDevices = 0 // Could be enhanced to track actual sessions
	}

	data, _ := database.GetSystemSummary(database.GetDB())

	c.JSON(200, gin.H{
		"status":  "ok",
		"message": "System summary information retrieved successfully",
		"data": gin.H{
			"totle_users":       totalUsers,
			"totle_agents":      totalAgents,
			"totle_devices":     totalDevices,
			"online_users":      onlineDevices,
			"session_devices":   sessionDevices,
			"system_memory_use": data["memory_usage"],
			"system_cpu_use":    data["cpu_usage"],
		},
	})
}

// LoginRequest user login request body
// @Description User login parameters
// @Tags User
// @Accept json
// @Produce json
// @Param data body LoginRequest true "Login parameters"
// @Success 200 {object} map[string]interface{} "Login successful, returns token and user information"
// @Router /user/login [post]
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ChangePasswordRequest change password request body
// @Description Change password parameters
// @Tags User
// @Accept json
// @Produce json
// @Param data body ChangePasswordRequest true "Change password parameters"
// @Success 200 {object} map[string]interface{} "Change password result"
// @Router /user/change-password [post]
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// handleLogin user login
// @Summary User login
// @Description User login interface
// @Tags User
// @Accept json
// @Produce json
// @Param data body LoginRequest true "Login parameters"
// @Success 200 {object} map[string]interface{} "Login successful, returns token and user information"
// @Router /user/login [post]
func (s *DefaultUserService) handleLogin(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Request parameter error",
			"error":   err.Error(),
		})
		return
	}

	// Get user information
	user, err := database.GetUserByUsername(database.GetDB(), req.Username)
	if err != nil || user == nil {
		c.JSON(401, gin.H{
			"status":  "error",
			"message": "Incorrect username or password",
		})
		return
	}

	// Verify password
	if !s.verifyPassword(req.Password, user.Password) {
		c.JSON(401, gin.H{
			"status":  "error",
			"message": "Incorrect username or password",
		})
		return
	}

	// Check user status
	if user.Status != 1 {
		c.JSON(401, gin.H{
			"status":  "error",
			"message": "Account has been disabled",
		})
		return
	}

	// Generate JWT token
	token, err := GenerateJWT(user.ID, user.Username)
	if err != nil {
		s.logger.Error("Failed to generate JWT: %v", err)
		c.JSON(500, gin.H{
			"status":  "error",
			"message": "Login failed",
		})
		return
	}

	// Update last login time
	database.UpdateUserLastLogin(database.GetDB(), user.ID)

	s.logger.Info("User login successful: %s", req.Username)
	role := user.Role
	// Check if admin, then send role field
	data := gin.H{
		"token":    token,
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
	}

	// Check if admin, then send role field
	if role != "user" {
		data["role"] = role
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"success": true,
		"message": "Login successful",
		"data":    data,
	})
}

// RegisterRequest user registration request body
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3"`
	Password string `json:"password" binding:"required,min=6"`
}

// handleRegister user registration
// @Summary User registration
// @Description User registration interface
// @Tags User
// @Accept json
// @Produce json
// @Param data body RegisterRequest true "Registration parameters"
// @Success 200 {object} map[string]interface{} "Registration result"
// @Router /user/register [post]
func (s *DefaultUserService) handleRegister(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Request parameter error",
			"error":   err.Error(),
		})
		return
	}

	// Check if username already exists
	existingUser, err := database.GetUserByUsername(database.GetDB(), req.Username)
	if err != nil && err != gorm.ErrRecordNotFound {
		s.logger.Error("Failed to check username: %v", err)
		c.JSON(500, gin.H{
			"status":  "error",
			"message": "Registration failed",
		})
		return
	}
	if existingUser != nil {
		c.JSON(409, gin.H{
			"status":  "error",
			"message": "Username already exists",
		})
		return
	}

	// Hash password
	hashedPassword := s.hashPassword(req.Password)

	// Create new user with role "user"
	newUser := &models.User{
		Username:  req.Username,
		Password:  hashedPassword,
		Role:      "user",
		Status:    1, // Active by default
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := database.GetDB().Create(newUser).Error; err != nil {
		s.logger.Error("Failed to create user: %v", err)
		c.JSON(500, gin.H{
			"status":  "error",
			"message": "Registration failed",
			"error":   err.Error(),
		})
		return
	}

	s.logger.Info("User registered successfully: %s", req.Username)
	c.JSON(200, gin.H{
		"status":  "ok",
		"message": "Registration successful",
	})
}

// handleLogout user logout
// @Summary User logout
// @Description User logout interface
// @Tags User
// @Produce json
// @Success 200 {object} map[string]interface{} "Logout result"
// @Router /user/logout [post]
func (s *DefaultUserService) handleLogout(c *gin.Context) {
	// Token blacklist mechanism can be implemented here
	c.JSON(200, gin.H{
		"status":  "ok",
		"message": "Logout successful",
	})
}

// handleGetProfile get user profile
// @Summary Get user profile
// @Description Get current logged in user's personal information
// @Tags User
// @Produce json
// @Success 200 {object} map[string]interface{} "User profile"
// @Router /user/profile [get]
func (s *DefaultUserService) handleGetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")

	user, err := database.GetUserByID(database.GetDB(), userID.(uint))
	if err != nil || user == nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": "User does not exist",
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"message": "User profile retrieved successfully",
		"data": gin.H{
			"user_id":    user.ID,
			"username":   user.Username,
			"nickname":   user.Nickname,
			"head_img":   user.HeadImg,
			"email":      user.Email,
			"created_at": user.CreatedAt,
			"updated_at": user.UpdatedAt,
		},
	})
}

// handleUpdateProfile update user profile
// @Summary Update user profile
// @Description Update current logged in user's personal information
// @Tags User
// @Accept json
// @Produce json
// @Param data body object true "User profile parameters"
// @Success 200 {object} map[string]interface{} "Updated user profile"
// @Router /user/profile [put]
func (s *DefaultUserService) handleUpdateProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var updateData struct {
		Nickname string `json:"nickname" binding:"omitempty,min=3,max=20"`
		Email    string `json:"email" binding:"omitempty,email"`
		HeadImg  string `json:"head_img" binding:"omitempty,url"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Request parameter error",
			"error":   err.Error(),
		})
		return
	}
	WithTx(c, func(tx *gorm.DB) error {
		user, err := database.GetUserByID(tx, userID.(uint))
		if err != nil {
			c.JSON(404, gin.H{
				"status":  "error",
				"message": "User does not exist",
			})
			return err
		}
		if updateData.Nickname != user.Nickname {
			err := database.UpdateUserNickname(tx, userID.(uint), updateData.Nickname)
			if err != nil {
				c.JSON(400, gin.H{
					"status":  "error",
					"message": "Failed to update nickname",
					"error":   err.Error(),
				})
				return err
			}
			user.Nickname = updateData.Nickname
		}
		if updateData.HeadImg != "" && updateData.HeadImg != user.HeadImg {
			err := database.UpdateUserHeadImg(tx, userID.(uint), updateData.HeadImg)
			if err != nil {
				c.JSON(400, gin.H{
					"status":  "error",
					"message": "Failed to update avatar",
					"error":   err.Error(),
				})
				return err
			}
			user.HeadImg = updateData.HeadImg
		}
		if updateData.Email != user.Email {
			err := database.UpdateUserEmail(tx, userID.(uint), updateData.Email)
			if err != nil {
				c.JSON(400, gin.H{
					"status":  "error",
					"message": "Failed to update email",
					"error":   err.Error(),
				})
				return err
			}
			user.Email = updateData.Email
		}
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Update successful",
		})
		return nil
	})
}

// handleChangePassword change password
// @Summary Change password
// @Description Change current logged in user's password
// @Tags User
// @Accept json
// @Produce json
// @Param data body ChangePasswordRequest true "Change password parameters"
// @Success 200 {object} map[string]interface{} "Change password result"
// @Router /user/change-password [post]
func (s *DefaultUserService) handleChangePassword(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Request parameter error",
			"error":   err.Error(),
		})
		return
	}

	// Get user information to verify old password
	user, err := database.GetUserByID(database.GetDB(), userID.(uint))
	if err != nil || user == nil {
		c.JSON(404, gin.H{
			"status":  "error",
			"message": "User does not exist",
		})
		return
	}

	// Verify old password
	if !s.verifyPassword(req.OldPassword, user.Password) {
		s.logger.Error(
			"User password change failed: incorrect old password: %s, old:%s, req:%s",
			user.Username,
			user.Password,
			req.OldPassword,
		)
		c.JSON(400, gin.H{
			"status":  "error",
			"message": "Incorrect old password",
		})
		return
	}

	// Update password
	hashedPassword := s.hashPassword(req.NewPassword)
	if err := database.UpdateUserPassword(database.GetDB(), userID.(uint), hashedPassword); err != nil {
		c.JSON(500, gin.H{
			"status":  "error",
			"message": "Password change failed",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"message": "Password changed successfully",
	})
}

// hashPassword password hashing
func (s *DefaultUserService) hashPassword(password string) string {
	hash := md5.Sum([]byte(password + "xiaozhi_salt"))
	return hex.EncodeToString(hash[:])
}

// verifyPassword verify password
func (s *DefaultUserService) verifyPassword(password, hashedPassword string) bool {
	return s.hashPassword(password) == hashedPassword
}

// handleConversationAudio serves conversation audio files
func (s *DefaultUserService) handleConversationAudio(c *gin.Context) {
	filePath := c.Param("filepath")
	if filePath == "" {
		c.JSON(400, gin.H{"error": "file path is required"})
		return
	}

	// Remove leading slash if present
	if len(filePath) > 0 && filePath[0] == '/' {
		filePath = filePath[1:]
	}

	// Construct full path to audio file
	var audioPath = filePath

	// Check if file exists
	if _, err := os.Stat(audioPath); os.IsNotExist(err) {
		s.logger.Error("Audio file not found: %s", audioPath)
		c.JSON(404, gin.H{"error": "audio file not found"})
		return
	}

	// Set appropriate content type for audio
	c.Header("Content-Type", "audio/wav")

	// Serve the file
	c.File(audioPath)
}
