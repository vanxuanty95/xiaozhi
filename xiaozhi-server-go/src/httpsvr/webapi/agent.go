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

// AgentCreateRequest create Agent request body
type AgentCreateRequest struct {
	Prompt       string   `json:"prompt"`
	Name         string   `json:"name"` // Agent name
	LLM          string   `json:"LLM"`
	Language     string   `json:"language"`     // Language, defaults to Chinese
	Voice        string   `json:"voice"`        // Voice, defaults to Wanwan Xiaohe voice ID
	VoiceName    string   `json:"voiceName"`    // Voice name, defaults to Wanwan Xiaohe
	ASRSpeed     int      `json:"asrSpeed"`     // ASR speech recognition speed, 1=patient, 2=normal, 3=fast
	SpeakSpeed   int      `json:"speakSpeed"`   // TTS character speech rate, 1=slow, 2=normal, 3=fast
	Tone         int      `json:"tone"`         // TTS character tone, 1-100, low-high
	EnabledTools []string `json:"enabledTools"` // List of enabled tool names (e.g., ["get_gold_price_vietnam", "local_time"])
}

// handleAgentCreate create Agent request body
// @Summary Create new agent
// @Description Create new agent
// @Tags Agent
// @Accept json
// @Produce json
// @Param data body AgentCreateRequest true "Agent creation parameters"
// @Success 200 {object} models.Agent "Creation successful, returns Agent information"
// @Router /user/agent/create [post]
func (s *DefaultUserService) handleAgentCreate(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req AgentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Convert enabledTools array to comma-separated string
	enabledToolsStr := ""
	if len(req.EnabledTools) > 0 {
		enabledToolsStr = strings.Join(req.EnabledTools, ",")
	}

	agent := &models.Agent{
		Prompt:       req.Prompt,
		Name:         req.Name,
		LLM:          req.LLM,
		Language:     req.Language,
		Voice:        req.Voice,
		VoiceName:    req.VoiceName,
		ASRSpeed:     req.ASRSpeed,
		SpeakSpeed:   req.SpeakSpeed,
		Tone:         req.Tone,
		EnabledTools: enabledToolsStr,
		UserID:       userID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	WithTx(c, func(tx *gorm.DB) error {
		if err := database.CreateAgent(tx, agent); err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": agent})
		return nil
	})
}

// AgentWithDeviceIDs build return structure with device id list
type AgentWithDeviceIDs struct {
	models.Agent
	DeviceIDs    []uint   `json:"deviceIDs"`
	EnabledTools []string `json:"enabledTools"` // Array format for frontend
}

// handleAgentList get Agent list
// @Summary Get all Agents for current user
// @Description Get all Agents for current user and their device ID list
// @Tags Agent
// @Produce json
// @Success 200 {object} []AgentWithDeviceIDs "Agent list"
// @Router /user/agent/list [get]
func (s *DefaultUserService) handleAgentList(c *gin.Context) {
	userID := c.GetUint("user_id")
	WithTx(c, func(tx *gorm.DB) error {
		agents, err := database.ListAgentsByUser(tx, userID)
		if err != nil {
			return err
		}
		var result []AgentWithDeviceIDs
		for _, agent := range agents {
			var ids []uint
			for _, d := range agent.Devices {
				ids = append(ids, d.ID)
			}

			// Convert enabledTools string to array
			var enabledTools []string
			if agent.EnabledTools != "" {
				enabledTools = strings.Split(agent.EnabledTools, ",")
				// Trim spaces
				for i, tool := range enabledTools {
					enabledTools[i] = strings.TrimSpace(tool)
				}
			}

			result = append(result, AgentWithDeviceIDs{
				Agent:        agent,
				DeviceIDs:    ids,
				EnabledTools: enabledTools,
			})
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": result})
		return nil
	})
}

// handleAgentGet get single Agent
// @Summary Get Agent with specified ID
// @Description Get Agent details by ID
// @Tags Agent
// @Produce json
// @Param id path int true "Agent ID"
// @Success 200 {object} models.Agent "Agent information"
// @Router /user/agent/{id} [get]
func (s *DefaultUserService) handleAgentGet(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	WithTx(c, func(tx *gorm.DB) error {
		agent, err := database.GetAgentByID(tx, uint(id))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
			return err
		}

		// Convert enabledTools to array for response
		var enabledTools []string
		if agent.EnabledTools != "" {
			enabledTools = strings.Split(agent.EnabledTools, ",")
			for i, tool := range enabledTools {
				enabledTools[i] = strings.TrimSpace(tool)
			}
		}

		// Create response with enabledTools as array
		response := map[string]interface{}{
			"id":                 agent.ID,
			"name":               agent.Name,
			"LLM":                agent.LLM,
			"language":           agent.Language,
			"voice":              agent.Voice,
			"voiceName":          agent.VoiceName,
			"prompt":             agent.Prompt,
			"asrSpeed":           agent.ASRSpeed,
			"speakSpeed":         agent.SpeakSpeed,
			"tone":               agent.Tone,
			"enabledTools":       enabledTools,
			"createdAt":          agent.CreatedAt,
			"updatedAt":          agent.UpdatedAt,
			"lastConversationAt": agent.LastConversationAt,
			"head_img":           agent.HeadImg,
			"description":        agent.Description,
			"catalogy_id":        agent.CatalogyID,
			"extra":              agent.Extra,
		}

		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": response})
		return nil
	})
}

// handleAgentUpdate update Agent
// @Summary Update Agent with specified ID
// @Description Update Agent information by ID
// @Tags Agent
// @Accept json
// @Produce json
// @Param id path int true "Agent ID"
// @Param data body AgentCreateRequest true "Agent update parameters"
// @Success 200 {object} models.Agent "Updated Agent information"
// @Router /user/agent/{id} [put]
func (s *DefaultUserService) handleAgentUpdate(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req AgentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	WithTx(c, func(tx *gorm.DB) error {
		agent, err := database.GetAgentByID(tx, uint(id))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
			return err
		}

		agent.Prompt = req.Prompt
		agent.Name = req.Name
		agent.LLM = req.LLM
		agent.Language = req.Language
		agent.Voice = req.Voice
		agent.VoiceName = req.VoiceName
		agent.ASRSpeed = req.ASRSpeed
		agent.SpeakSpeed = req.SpeakSpeed
		agent.Tone = req.Tone

		// Update enabled tools
		if req.EnabledTools != nil {
			if len(req.EnabledTools) > 0 {
				agent.EnabledTools = strings.Join(req.EnabledTools, ",")
			} else {
				agent.EnabledTools = ""
			}
		}

		agent.UpdatedAt = time.Now() // Update modification time
		if agent.CreatedAt.IsZero() {
			agent.CreatedAt = time.Now() // If creation time not set, set to current time
		}

		if err := database.UpdateAgent(tx, agent); err != nil {
			return err
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": agent})
		return nil
	})
}

// handleAgentDelete delete Agent
// @Summary Delete Agent with specified ID
// @Description Delete Agent by ID
// @Tags Agent
// @Produce json
// @Param id path int true "Agent ID"
// @Success 200 {object} map[string]interface{} "Deletion result"
// @Router /user/agent/{id} [delete]
func (s *DefaultUserService) handleAgentDelete(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		s.logger.Error("Invalid Agent ID: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	WithTx(c, func(tx *gorm.DB) error {
		if err := database.DeleteAgent(tx, uint(id), userID); err != nil {
			s.logger.Error("Failed to delete Agent: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return err
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
		return nil
	})
}

// handleAgentHistoryDialogList get Agent conversation record list
// @Summary Get Agent conversation record list
// @Description Get conversation record list for specified Agent (filtered by current user)
// @Tags Agent
// @Produce json
// @Param id path int true "Agent ID"
// @Success 200 {object} []models.AgentDialog "Conversation record list"
// @Router /user/agent/history_dialog_list/{id} [post]
func (s *DefaultUserService) handleAgentHistoryDialogList(c *gin.Context) {
	userID := c.GetUint("user_id")
	agentID := c.Param("id")
	id, err := strconv.Atoi(agentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid agent id"})
		return
	}

	// Verify agent belongs to user
	agent, err := database.GetAgentByIDAndUser(database.GetDB(), uint(id), userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "agent not found or access denied"})
		return
	}

	WithTx(c, func(tx *gorm.DB) error {
		dialogs, err := database.GetAgentDialogsWithoutDetailByIDAndUser(tx, agent.ID, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return err
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": dialogs})
		return nil
	})
}

// handleAgentGetHistoryDialog get Agent's single conversation record
// @Summary Get Agent's single conversation record
// @Description Get Agent's single conversation record by conversation ID (filtered by current user)
// @Tags Agent
// @Produce json
// @Param dialog_id path int true "Conversation ID"
// @Success 200 {object} models.AgentDialog "Conversation record"
// @Router /user/agent/history_dialog/{dialog_id} [get]
func (s *DefaultUserService) handleAgentGetHistoryDialog(c *gin.Context) {
	userID := c.GetUint("user_id")
	dialogID := c.Param("dialog_id")
	id, err := strconv.Atoi(dialogID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid dialog id"})
		return
	}
	WithTx(c, func(tx *gorm.DB) error {
		dialog, err := database.GetAgentDialogByIDAndUser(tx, uint(id), userID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "dialog not found or access denied"})
			return err
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "data": dialog})
		return nil
	})
}

// handleAgentDeleteHistoryDialog delete Agent's single conversation record
// @Summary Delete Agent's single conversation record
// @Description Delete Agent's single conversation record by conversation ID (filtered by current user)
// @Tags Agent
// @Produce json
// @Param dialog_id path int true "Conversation ID"
// @Success 200 {object} map[string]interface{} "Deletion result"
// @Router /user/agent/history_dialog/{dialog_id} [delete]
func (s *DefaultUserService) handleAgentDeleteHistoryDialog(c *gin.Context) {
	userID := c.GetUint("user_id")
	dialogID := c.Param("dialog_id")
	id, err := strconv.Atoi(dialogID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid dialog id"})
		return
	}
	WithTx(c, func(tx *gorm.DB) error {
		if err := database.DeleteAgentDialogByIDAndUser(tx, uint(id), userID); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "dialog not found or access denied"})
			return err
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
		return nil
	})
}
