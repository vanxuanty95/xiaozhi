package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/core/types"
	"xiaozhi-server-go/src/httpsvr/vision"
	"xiaozhi-server-go/src/models"
)

func (h *ConnectionHandler) initMCPResultHandlers() {
	// Initialize MCP result handlers
	// More handler initialization logic can be added here
	h.mcpResultHandlers = map[string]MCPResultHandler{
		"mcp_handler_exit":         h.mcp_handler_exit,
		"mcp_handler_take_photo":   h.mcp_handler_take_photo,
		"mcp_handler_change_voice": h.mcp_handler_change_voice,
		"mcp_handler_change_role":  h.mcp_handler_change_role,
		"mcp_handler_play_music":   h.mcp_handler_play_music,
		"mcp_handler_switch_agent": h.mcp_handler_switch_agent,
	}
}

// mcp_handler_switch_agent handles switch agent request, parameters can be {"agent_id": <number>} or {"agent_id": "123"} or {"agent_name": "name"}
func (h *ConnectionHandler) mcp_handler_switch_agent(args interface{}) string {
	var newAgentID uint = 0
	var agentName string

	switch v := args.(type) {
	case map[string]interface{}:
		if idv, ok := v["agent_id"]; ok {
			switch idt := idv.(type) {
			case float64:
				newAgentID = uint(idt)
			case int:
				newAgentID = uint(idt)
			case string:
				if n, err := strconv.Atoi(idt); err == nil {
					newAgentID = uint(n)
				}
			}
		}
		if namev, ok := v["agent_name"]; ok {
			if s, ok2 := namev.(string); ok2 {
				agentName = s
			}
		}
	case string:
		// If string is passed directly, try to parse as numeric ID, otherwise use as name
		if n, err := strconv.Atoi(v); err == nil {
			newAgentID = uint(n)
		} else {
			agentName = v
		}
	case float64:
		newAgentID = uint(v)
	case int:
		newAgentID = uint(v)
	default:
		h.logger.Error("mcp_handler_switch_agent: unsupported arg type %T", v)
		h.SystemSpeak(h.L("switch_agent_failed_param"))
		return "Switch agent failed: parameter format error"
	}

	if newAgentID != 0 && newAgentID == h.agentID {
		h.logger.Info("mcp_handler_switch_agent: already using agent %d", newAgentID)
		h.SystemSpeak(h.L("already_using_agent"))
		return "You are already using this agent, no need to switch"
	}

	device, err := database.FindDeviceByID(database.GetDB(), h.deviceID) // Ensure device exists
	if err != nil || device == nil {
		h.logger.Error("mcp_handler_switch_agent: FindDeviceByID failed: %v", err)
		h.SystemSpeak(h.L("switch_agent_failed_device_info"))
		return "Switch agent failed: unable to get device information"
	}

	// First try to find agents belonging to the device's user
	var agents []models.Agent
	if device.UserID != nil {
		agents, err = database.ListAgentsByUser(database.GetDB(), *device.UserID)
		if err != nil {
			h.logger.Error("mcp_handler_switch_agent: ListAgentsByUser failed for user %d: %v", *device.UserID, err)
			// Fall through to try admin agents
		}
	}
	// If no agents found for user, fall back to admin's agents
	if len(agents) == 0 {
		agents, err = database.ListAgentsByUser(database.GetDB(), database.AdminUserID)
		if err != nil {
			h.logger.Error("mcp_handler_switch_agent: ListAgentsByUser failed: %v", err)
			h.SystemSpeak(h.L("switch_agent_failed_agent_list"))
			return "Switch agent failed: unable to get agent list"
		}
	}

	for _, ag := range agents {
		if ag.ID == newAgentID || (agentName != "" && strings.ToLower(ag.Name) == strings.ToLower(agentName)) {
			// Found corresponding agent
			h.logger.Info("mcp_handler_switch_agent: found agent %d, name %s", ag.ID, ag.Name)
			h.agentID = ag.ID
			device.AgentID = &ag.ID
			database.UpdateDevice(database.GetDB(), device) // Update device's agent_id
			agent, prompt := h.InitWithAgent()
			// Update dialogue system prompt and keep recent context
			h.dialogueManager.SetSystemMessage(prompt)
			h.dialogueManager.KeepRecentMessages(1)
			// Re-check and switch providers
			h.checkTTSProvider(agent, h.config)
			h.checkLLMProvider(agent, h.config)

			if agent != nil && agent.Name != "" {
				h.SystemSpeak(h.L("switched_to_agent", agent.Name))
			} else {
				h.SystemSpeak(h.L("switched_to_new_agent"))
			}
			return "Switch agent successful"
		}
	}
	h.SystemSpeak(h.L("no_corresponding_agent_found"))
	return "Switch agent failed: no corresponding agent found"
}

func (h *ConnectionHandler) handleMCPResultCall(result types.ActionResponse) string {
	errResult := "Tool call failed"
	// Get result first
	if result.Action != types.ActionTypeCallHandler {
		h.logger.Error("handleMCPResultCall: result.Action is not ActionTypeCallHandler, but %d", result.Action)
		return errResult
	}
	if result.Result == nil {
		h.logger.Error("handleMCPResultCall: result.Result is nil")
		return errResult
	}

	// Extract result.Result structure, including function name and parameters
	if Caller, ok := result.Result.(types.ActionResponseCall); ok {
		if handler, exists := h.mcpResultHandlers[Caller.FuncName]; exists {
			// Call corresponding handler function
			resultStr := handler(Caller.Args)
			return resultStr
		} else {
			h.logger.Error("handleMCPResultCall: no handler found for function %s", Caller.FuncName)
		}
	} else {
		h.logger.Error("handleMCPResultCall: result.Result is not a map[string]interface{}")
	}
	return errResult
}

func (h *ConnectionHandler) mcp_handler_play_music(args interface{}) string {
	// Support both legacy string args and new structured args.
	switch v := args.(type) {
	case string:
		h.logger.Info("mcp_handler_play_music: %s", v)
		// Ask device to play via its built-in MCP music tool.
		h.sendMCPToolCallMessage("self.music.play_song", map[string]any{
			"song_name":   v,
			"artist_name": "",
		})
		return "Playing music: " + v
	case map[string]any:
		// New behavior: potentially use YouTube via MCP.
		songName, _ := v["song_name"].(string)
		source, _ := v["source"].(string)
		youtubeQuery, _ := v["youtube_query"].(string)
		if youtubeQuery == "" {
			youtubeQuery = songName
		}

		if songName == "" {
			h.logger.Error("mcp_handler_play_music: missing song_name in args")
			return "Play music failed: song name missing"
		}

		// If explicitly requested YouTube, pass through the query in a ytsearch prefix so /stream_pcm
		// can reliably detect YouTube mode.
		songArg := songName
		if source == "youtube" {
			q := youtubeQuery
			if q == "" {
				q = songName
			}
			if strings.HasPrefix(q, "http://") || strings.HasPrefix(q, "https://") || strings.HasPrefix(q, "ytsearch") {
				songArg = q
			} else {
				songArg = "ytsearch1:" + q
			}
		}

		h.logger.Info("mcp_handler_play_music: sending device play_song: %s", songArg)
		h.sendMCPToolCallMessage("self.music.play_song", map[string]any{
			"song_name":   songArg,
			"artist_name": "",
		})
		return "Playing music: " + songName
	default:
		h.logger.Error("mcp_handler_play_music: unsupported args type %T", args)
	}
	return "Play music failed: parameter format error"
}

func (h *ConnectionHandler) mcp_handler_change_voice(args interface{}) string {
	if voice, ok := args.(string); ok {
		h.logger.Info("mcp_handler_change_voice: %s", voice)
		if err, voiceName := h.providers.tts.SetVoice(voice); err != nil {
			h.logger.Error("mcp_handler_change_voice: SetVoice failed: %v", err)
			h.SystemSpeak(h.L("voice_switch_failed_no_voice", voice))
			return "Voice switch failed, no voice called " + voice
		} else {
			h.LogInfo(fmt.Sprintf("mcp_handler_change_voice: SetVoice success: %s", voiceName))
			h.SystemSpeak(h.L("switched_to_voice", voice))
			return "Voice switch successful, current voice: " + voiceName
		}
	} else {
		h.logger.Error("mcp_handler_change_voice: args is not a string")
		return "Voice switch failed: parameter format error"
	}
}

func (h *ConnectionHandler) mcp_handler_change_role(args interface{}) string {
	if params, ok := args.(map[string]string); ok {
		role := params["role"]
		prompt := params["prompt"]

		h.logger.Info("mcp_handler_change_role: %s", role)
		h.dialogueManager.SetSystemMessage(prompt)
		h.dialogueManager.KeepRecentMessages(5) // Keep recent 5 messages
		if getter, ok := h.providers.tts.(ttsConfigGetter); ok {
			ttsProvider := getter.Config().Type
			if ttsProvider == "edge" {
				if role == "Shaanxi Girlfriend" {
					h.providers.tts.SetVoice("zh-CN-shaanxi-XiaoniNeural") // Shaanxi girlfriend voice
				} else if role == "English Teacher" {
					h.providers.tts.SetVoice("zh-CN-XiaoyiNeural") // English teacher voice
				} else if role == "Curious Little Boy" {
					h.providers.tts.SetVoice("zh-CN-YunxiNeural") // Curious little boy voice
				}
			}
		}
		h.SystemSpeak(h.L("switched_to_role", role))
		return "Role switch successful: " + role
	} else {
		h.logger.Error("mcp_handler_change_role: args is not a string")
		return "Role switch failed: parameter format error"
	}
}

func (h *ConnectionHandler) mcp_handler_exit(args interface{}) string {
	if text, ok := args.(string); ok {
		h.closeAfterChat = true
		h.SystemSpeak(text)
		return "About to end conversation: " + text
	} else {
		h.logger.Error("mcp_handler_exit: args is not a string")
		return "End conversation failed: parameter format error"
	}
}

func (h *ConnectionHandler) mcp_handler_take_photo(args interface{}) string {
	// Special handling for take photo function, parse as VisionResponse
	resultStr, _ := args.(string)
	var visionResponse vision.VisionResponse
	if err := json.Unmarshal([]byte(resultStr), &visionResponse); err != nil {
		h.logger.Error("Failed to parse VisionResponse: %v", err)
		return "Take photo failed: unable to parse response result"
	}

	if !visionResponse.Success {
		h.logger.Error("Take photo failed: %s", visionResponse.Message)
		h.genResponseByLLM(context.Background(), h.dialogueManager.GetLLMDialogue(), h.talkRound)
		return "Take photo failed: " + visionResponse.Message
	}

	h.SystemSpeak(visionResponse.Result)
	return "Take photo successful: " + visionResponse.Result
}
