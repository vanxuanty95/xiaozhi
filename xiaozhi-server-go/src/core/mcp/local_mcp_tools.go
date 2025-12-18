package mcp

import (
	"context"
	"strings"
	"time"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/core/types"
	"xiaozhi-server-go/src/core/utils"

	"gorm.io/gorm"
)

func (c *LocalClient) AddToolExit() error {
	InputSchema := ToolInputSchema{
		Type: "object",
		Properties: map[string]any{
			"say_goodbye": map[string]any{
				"type":        "string",
				"description": "A friendly farewell message to end the conversation",
			},
		},
		Required: []string{"say_goodbye"},
	}

	c.AddTool("exit",
		"Called when the user wants to end the conversation or exit the system",
		InputSchema,
		func(ctx context.Context, args map[string]any) (interface{}, error) {
			c.logger.Info("User requested to exit conversation, farewell message: %s", args["say_goodbye"])
			res := types.ActionResponse{
				Action: types.ActionTypeCallHandler, // Action type
				Result: types.ActionResponseCall{
					FuncName: "mcp_handler_exit",  // Function name
					Args:     args["say_goodbye"], // Function arguments
				},
			}
			return res, nil
		})

	return nil
}

func (c *LocalClient) AddToolTime() error {
	InputSchema := ToolInputSchema{
		Type:       "object",
		Properties: map[string]any{},
		Required:   []string{},
	}

	c.AddTool("get_time",
		"Called to get today's date or current time information",
		InputSchema,
		func(ctx context.Context, args map[string]any) (interface{}, error) {
			// Get deviceID from LocalClient
			c.mu.RLock()
			deviceID := c.deviceID
			c.mu.RUnlock()

			var language string
			var country string
			var timezoneOffset int

			// Get device information if deviceID is available
			if deviceID != "" {
				device, err := database.FindDeviceByID(database.GetDB(), deviceID)
				if err == nil && device != nil && err != gorm.ErrRecordNotFound {
					language = device.Language
					if language != "" {
						country = utils.GetCountryFromLanguage(language)
						timezoneOffset = utils.GetTimezoneOffsetFromLanguage(language)
					}
				}
			}

			// Get current time in UTC
			now := time.Now().UTC()

			// Apply timezone offset if we have country information
			if timezoneOffset != 0 {
				// Convert offset from minutes to duration
				offsetDuration := time.Duration(timezoneOffset) * time.Minute
				now = now.Add(offsetDuration)
			} else {
				// Fallback to server's local time
				now = time.Now()
			}

			timeStr := now.Format("2006-01-02 15:04:05")
			week := now.Weekday().String()

			// Build response string
			var str string
			if country != "" {
				str = "The current time in " + country + " is " + timeStr + ", today is " + week + "."
			} else if language != "" {
				str = "The current time (based on language " + language + ") is " + timeStr + ", today is " + week + "."
			} else {
				str = "The current time is " + timeStr + ", today is " + week + "."
			}

			res := types.ActionResponse{
				Action: types.ActionTypeReqLLM, // Action type
				Result: str,                    // Function result
			}
			return res, nil
		})

	return nil
}

func (c *LocalClient) AddToolChangeRole() error {
	roles := c.cfg.Roles
	prompts := map[string]string{}
	roleNames := ""
	if roles == nil {
		c.logger.Warn(
			"AddToolChangeRole: roles settings is nil or empty, Skipping tool registration",
		)
		return nil
	} else {
		for _, role := range roles {

			prompts[role.Name] = role.Description
			roleNames += role.Name + ", "
		}
	}

	InputSchema := ToolInputSchema{
		Type: "object",
		Properties: map[string]any{
			"role": map[string]any{
				"type":        "string",
				"description": "New role name",
			},
		},
		Required: []string{"role"},
	}

	c.AddTool("change_role",
		"Called when user wants to switch role/model personality/assistant name. Available roles: ["+roleNames+"]",
		InputSchema,
		func(ctx context.Context, args map[string]any) (interface{}, error) {
			role := args["role"].(string)
			res := types.ActionResponse{
				Action: types.ActionTypeCallHandler, // Action type
				Result: types.ActionResponseCall{
					FuncName: "mcp_handler_change_role", // Function name
					Args: map[string]string{
						"role":   role, // Function arguments
						"prompt": prompts[role],
					},
				},
			}
			return res, nil
		})

	return nil
}

func (c *LocalClient) AddToolChangeVoice() error {
	voices := []configs.VoiceInfo{}
	if ttsType, ok := c.cfg.SelectedModule["TTS"]; ok && ttsType != "" {
		voices = c.cfg.TTS[ttsType].SupportedVoices
	}
	voiceDesArr := []string{}
	for _, v := range voices {
		voiceDesArr = append(voiceDesArr, v.Name+"("+v.DisplayName+"-"+v.Sex+")："+v.Description)
	}
	voiceDes := strings.Join(voiceDesArr, ", ")

	InputSchema := ToolInputSchema{
		Type: "object",
		Properties: map[string]any{
			"voice": map[string]any{
				"type":        "string",
				"description": "New voice name, the first part of the voice description",
			},
		},
		Required: []string{"voice"},
	}

	c.AddTool("change_voice",
		"Called when user wants to change the role voice or tone. Currently supported voices: "+voiceDes,
		InputSchema,
		func(ctx context.Context, args map[string]any) (interface{}, error) {
			voice := args["voice"].(string)
			res := types.ActionResponse{
				Action: types.ActionTypeCallHandler, // Action type
				Result: types.ActionResponseCall{
					FuncName: "mcp_handler_change_voice", // Function name
					Args:     voice,                      // Function arguments
				},
			}
			return res, nil
		})

	return nil
}

func (c *LocalClient) AddToolPlayMusic() error {
	InputSchema := ToolInputSchema{
		Type: "object",
		Properties: map[string]any{
			"song_name": map[string]any{
				"type":        "string",
				"description": "Song name. If user doesn't specify a song name, use 'random'. If explicitly specified, return the music name. Examples: ```User: play Two Tigers\nParameter: Two Tigers``` ```User: play music\nParameter: random```",
			},
			"source": map[string]any{
				"type":        "string",
				"description": "Optional music source. Use 'youtube' to play from YouTube; default is local music library.",
			},
			"youtube_query": map[string]any{
				"type":        "string",
				"description": "Optional YouTube URL or search term when source is 'youtube'. If empty, use song_name.",
			},
		},
		Required: []string{"song_name"},
	}

	c.AddTool("play_music",
		"Called when user wants to play music/listen to songs/sing",
		InputSchema,
		func(ctx context.Context, args map[string]any) (interface{}, error) {
			songName := args["song_name"].(string)
			source, _ := args["source"].(string)
			youtubeQuery, _ := args["youtube_query"].(string)
			if youtubeQuery == "" {
				youtubeQuery = songName
			}

			// For now we just pass through the original song name; the connection handler
			// will decide whether to use local music or call the YouTube MCP tool based on context.
			res := types.ActionResponse{
				Action: types.ActionTypeCallHandler, // Action type
				Result: types.ActionResponseCall{
					FuncName: "mcp_handler_play_music", // Function name
					Args: map[string]any{
						"song_name":     songName,
						"source":        source,
						"youtube_query": youtubeQuery,
					}, // Function arguments
				},
			}
			return res, nil
		})

	return nil
}

func (c *LocalClient) AddToolSwitchAgent() error {
	InputSchema := ToolInputSchema{
		Type: "object",
		Properties: map[string]any{
			"agent_id": map[string]any{
				"type":        "number",
				"description": "The agent ID to switch to",
			},
			"agent_name": map[string]any{
				"type":        "string",
				"description": "Agent name",
			},
		},
		Required: []string{},
	}

	c.AddTool("switch_agent",
		"Called if and only if the user says 'switch to {name} agent' or 'switch agent to {name}'. Strictly validate the format. If the user hasn't explicitly specified the agent id or name to switch to, confirm with the user first, don't call this tool directly. When calling, must provide either agent_id (number) or agent_name (string)",
		InputSchema,
		func(ctx context.Context, args map[string]any) (interface{}, error) {
			// Validate that at least one parameter is provided
			if _, hasID := args["agent_id"]; !hasID {
				if _, hasName := args["agent_name"]; !hasName {
					c.logger.Warn("switch_agent: must provide either agent_id or agent_name")
					return types.ActionResponse{
						Action: types.ActionTypeReqLLM,
						Result: "Switching agent requires providing agent ID or name",
					}, nil
				}
			}

			// Pass the complete parameters to the connection handler's handler, which will parse and execute the switch
			res := types.ActionResponse{
				Action: types.ActionTypeCallHandler,
				Result: types.ActionResponseCall{
					FuncName: "mcp_handler_switch_agent",
					Args:     args,
				},
			}
			return res, nil
		})

	return nil
}
