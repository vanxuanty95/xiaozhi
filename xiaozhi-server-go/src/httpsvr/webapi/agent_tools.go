package webapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/core/mcp"
	"xiaozhi-server-go/src/core/utils"

	"github.com/gin-gonic/gin"
)

// handleGetAvailableTools returns list of available MCP tools for agent configuration
// @Summary Get available MCP tools
// @Description Get list of all available MCP tools that can be enabled for agents
// @Tags Agent
// @Produce json
// @Success 200 {object} []object "List of available tools"
// @Router /user/agent/available-tools [get]
func (s *DefaultUserService) handleGetAvailableTools(c *gin.Context) {
	userID := c.GetUint("user_id")

	// Create a temporary MCP manager to get available tools
	mcpManager := mcp.NewManagerForPool(utils.DefaultLogger, configs.Cfg)

	var tools []struct {
		Name               string `json:"name"`
		Description        string `json:"description"`
		Category           string `json:"category"`
		Requires           string `json:"requires,omitempty"`
		RequiresConfigured bool   `json:"requiresConfigured"`
	}

	googleConnected := userHasGoogleOAuth(userID)

	if mcpManager != nil {
		// Get all tools with descriptions
		allTools := mcpManager.GetAllAvailableTools()
		for _, tool := range allTools {
			if tool.Function != nil {
				category := "mcp"
				// Determine category based on tool name prefix
				if len(tool.Function.Name) >= 6 && tool.Function.Name[:6] == "local_" {
					category = "local"
				} else if len(tool.Function.Name) >= 4 && tool.Function.Name[:4] == "mcp_" {
					category = "mcp"
				}

				requires := ""
				requiresConfigured := true
				if requiresGoogleOAuth(tool.Function.Name) {
					requires = "google_oauth"
					requiresConfigured = googleConnected
				}

				tools = append(tools, struct {
					Name               string `json:"name"`
					Description        string `json:"description"`
					Category           string `json:"category"`
					Requires           string `json:"requires,omitempty"`
					RequiresConfigured bool   `json:"requiresConfigured"`
				}{
					Name:               tool.Function.Name,
					Description:        tool.Function.Description,
					Category:           category,
					Requires:           requires,
					RequiresConfigured: requiresConfigured,
				})
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"data":   tools,
	})
}

func requiresGoogleOAuth(toolName string) bool {
	// Both MCP and local tools can be listed, but only these require Google OAuth.
	// Tool names are typically prefixed with "mcp_" or "local_".
	return strings.HasSuffix(toolName, "send_email") ||
		strings.HasSuffix(toolName, "check_schedule") ||
		strings.HasSuffix(toolName, "add_schedule")
}

func userHasGoogleOAuth(userID uint) bool {
	if userID == 0 {
		return false
	}
	cred, err := database.GetServiceCredentialByUserAndService(database.GetDB(), userID, "email")
	if err != nil || cred == nil || cred.Credentials == "" {
		return false
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(cred.Credentials), &m); err != nil {
		return false
	}
	// Consider Google connected if refresh_token exists.
	if rt, _ := m["refresh_token"].(string); strings.TrimSpace(rt) != "" {
		return true
	}
	// Backward compatibility: some code may store as provider=gmail with refresh_token.
	if provider, _ := m["provider"].(string); strings.ToLower(strings.TrimSpace(provider)) == "gmail" {
		if rt, _ := m["refresh_token"].(string); strings.TrimSpace(rt) != "" {
			return true
		}
	}
	return false
}
