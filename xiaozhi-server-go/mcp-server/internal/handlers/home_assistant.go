package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"xiaozhi-mcp-server/pkg/homeassistant"

	"github.com/mark3labs/mcp-go/mcp"
)

// HomeAssistantHandler handles Home Assistant commands
type HomeAssistantHandler struct{}

// NewHomeAssistantHandler creates a new Home Assistant handler
func NewHomeAssistantHandler() *HomeAssistantHandler {
	return &HomeAssistantHandler{}
}

// Name returns the tool name
func (h *HomeAssistantHandler) Name() string {
	return "send_home_assistant_command"
}

// Description returns the tool description
func (h *HomeAssistantHandler) Description() string {
	return "Send a command to Home Assistant to control devices or services"
}

// InputSchema returns the JSON schema for tool parameters
func (h *HomeAssistantHandler) InputSchema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entity_id": map[string]interface{}{
				"type":        "string",
				"description": "Home Assistant entity ID (e.g., 'light.living_room')",
			},
			"service": map[string]interface{}{
				"type":        "string",
				"description": "Service to call (e.g., 'turn_on', 'turn_off', 'set_brightness')",
			},
			"service_data": map[string]interface{}{
				"type":        "object",
				"description": "Additional service data as key-value pairs",
			},
		},
		Required: []string{"entity_id", "service"},
	}
}

// Handle executes the Home Assistant command
func (h *HomeAssistantHandler) Handle(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Printf("[Handler] 🏠 HomeAssistantHandler: Starting to send command")

	// Extract credentials from args (passed by main server from database)
	credentials, _ := args["_credentials"].(map[string]interface{})

	// Remove credentials from args to avoid exposing them in logs
	delete(args, "_credentials")

	entityID, _ := args["entity_id"].(string)
	service, _ := args["service"].(string)
	serviceData, _ := args["service_data"].(map[string]interface{})

	log.Printf("[Handler] 🏠 HomeAssistantHandler: Parameters - Entity: %s, Service: %s, ServiceData: %+v",
		entityID, service, serviceData)

	if entityID == "" || service == "" {
		log.Printf("[Handler] ❌ HomeAssistantHandler: Missing required parameters")
		return mcp.NewToolResultError("Missing required parameters: entity_id and service are required"), nil
	}

	if credentials == nil {
		log.Printf("[Handler] ⚠️  HomeAssistantHandler: Home Assistant credentials not configured")
		message := fmt.Sprintf(
			"Home Assistant service is not yet configured. Please configure Home Assistant API credentials in the service credentials page. (Would call service '%s' on entity '%s')",
			service,
			entityID,
		)
		return mcp.NewToolResultText(message), nil
	}

	log.Printf("[Handler] 🏠 HomeAssistantHandler: Creating Home Assistant client")
	// Create Home Assistant client
	haClient, err := homeassistant.NewClient(credentials)
	if err != nil {
		log.Printf("[Handler] ❌ HomeAssistantHandler: Failed to create client: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create Home Assistant client: %v", err)), nil
	}

	log.Printf("[Handler] 🏠 HomeAssistantHandler: Calling service '%s' on entity '%s'", service, entityID)
	// Call service
	result, err := haClient.CallService(entityID, service, serviceData)
	if err != nil {
		log.Printf("[Handler] ❌ HomeAssistantHandler: Failed to call service: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to call Home Assistant service: %v", err)), nil
	}

	log.Printf("[Handler] 🏠 HomeAssistantHandler: Service call successful, formatting response")
	// Format response
	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	message := fmt.Sprintf("Home Assistant service '%s' called successfully on entity '%s'.\nResult: %s", service, entityID, string(resultJSON))

	log.Printf("[Handler] ✅ HomeAssistantHandler: Successfully completed command")
	return mcp.NewToolResultText(message), nil
}
