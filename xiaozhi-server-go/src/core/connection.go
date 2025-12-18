package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/core/auth"
	"xiaozhi-server-go/src/core/chat"
	"xiaozhi-server-go/src/core/function"
	"xiaozhi-server-go/src/core/image"
	"xiaozhi-server-go/src/core/mcp"
	"xiaozhi-server-go/src/core/pool"
	"xiaozhi-server-go/src/core/providers"
	"xiaozhi-server-go/src/core/providers/asr"
	"xiaozhi-server-go/src/core/providers/llm"
	"xiaozhi-server-go/src/core/providers/tts"
	"xiaozhi-server-go/src/core/providers/vlllm"
	"xiaozhi-server-go/src/core/types"
	"xiaozhi-server-go/src/core/utils"
	"xiaozhi-server-go/src/models"
	"xiaozhi-server-go/src/task"

	"github.com/google/uuid"
	"github.com/sashabaranov/go-openai"
	"gorm.io/gorm"
)

type MCPResultHandler func(args interface{}) string

// Connection unified connection interface
type Connection interface {
	// Send message
	WriteMessage(messageType int, data []byte) error
	// Read message
	ReadMessage(stopChan <-chan struct{}) (messageType int, data []byte, err error)
	// Close connection
	Close() error
	// Get connection ID
	GetID() string
	// Get connection type
	GetType() string
	// Check connection status
	IsClosed() bool
	// Get last active time
	GetLastActiveTime() time.Time
	// Check if expired
	IsStale(timeout time.Duration) bool
}

type ttsConfigGetter interface {
	Config() *tts.Config
}

type llmConfigGetter interface {
	Config() *llm.Config
}

type asrConfigGetter interface {
	Config() *asr.Config
}

// ConnectionHandler connection handler structure
type ConnectionHandler struct {
	// Ensure AsrEventListener interface is implemented
	_                providers.AsrEventListener
	config           *configs.Config
	logger           *utils.Logger
	conn             Connection
	closeOnce        sync.Once
	taskMgr          *task.TaskManager
	authManager      *auth.AuthManager // Authentication manager
	safeCallbackFunc func(func(*ConnectionHandler)) func()
	providers        struct {
		asr   providers.ASRProvider
		llm   providers.LLMProvider
		tts   providers.TTSProvider
		vlllm *vlllm.Provider // VLLLM provider, optional
	}

	initialVoice    string // Initial voice name
	ttsProviderName string // Default TTS provider name
	voiceName       string // Voice name
	initialTTSRate  string // Initial TTS rate (for pooled providers restore)
	initialTTSType  string // Initial pooled TTS provider type (used to avoid restoring settings onto a switched provider)

	// Session related
	sessionID      string            // Device-server session ID
	deviceID       string            // Device ID
	clientId       string            // Client ID
	headers        map[string]string // HTTP header information
	transportType  string            // Transport type
	deviceLanguage string            // Device language/locale hint (e.g. "zh-CN", "en-US")

	// Client audio related
	clientAudioFormat        string
	clientAudioSampleRate    int
	clientAudioChannels      int
	clientAudioFrameDuration int

	serverAudioFormat        string // Server audio format
	serverAudioSampleRate    int
	serverAudioChannels      int
	serverAudioFrameDuration int

	clientListenMode string
	isDeviceVerified bool
	closeAfterChat   bool

	// Agent related
	agentID      uint          // Agent ID bound to device
	enabledTools []string      // Enabled tools list
	tools        []openai.Tool // Cached tools list
	// Voice processing related
	serverVoiceStop int32 // 1 means true server voice stop, no more voice data will be sent

	opusDecoder *utils.OpusDecoder // Opus decoder

	// Dialogue related
	dialogueManager     *chat.DialogueManager
	tts_last_text_index int
	client_asr_text     string // Client ASR text
	quickReplyCache     *utils.QuickReplyCache

	// Concurrency control
	stopChan         chan struct{}
	clientAudioQueue chan []byte
	clientTextQueue  chan string

	// TTS task queue
	ttsQueue chan struct {
		text      string
		round     int // Round number
		textIndex int
	}

	audioMessagesQueue chan struct {
		filepath  string
		text      string
		round     int // Round number
		textIndex int
	}

	talkRound      int       // Round counter
	roundStartTime time.Time // Round start time
	// functions
	functionRegister *function.FunctionRegistry
	mcpManager       *mcp.Manager

	mcpResultHandlers map[string]MCPResultHandler // MCP handler mapping
	ctx               context.Context

	// Conversation saving with audio
	conversationAudioFiles []string // Track user audio files for conversation saving
	conversationID         string   // Conversation ID for saving
	userID                 uint     // User ID for saving conversation
	currentUserAudioBuffer []byte   // Buffer to accumulate user audio data
	userAudioRound         int      // Track which round the current audio buffer belongs to
}

// NewConnectionHandler creates a new connection handler
func NewConnectionHandler(
	config *configs.Config,
	providerSet *pool.ProviderSet,
	logger *utils.Logger,
	req *http.Request,
	ctx context.Context,
) *ConnectionHandler {
	handler := &ConnectionHandler{
		config:           config,
		logger:           logger,
		clientListenMode: "auto",
		stopChan:         make(chan struct{}),
		clientAudioQueue: make(chan []byte, 100),
		clientTextQueue:  make(chan string, 100),
		ttsQueue: make(chan struct {
			text      string
			round     int // Round number
			textIndex int
		}, 100),
		audioMessagesQueue: make(chan struct {
			filepath  string
			text      string
			round     int // Round number
			textIndex int
		}, 100),

		tts_last_text_index: -1,

		talkRound: 0,

		serverAudioFormat:        "opus", // Default to Opus format
		serverAudioSampleRate:    24000,
		serverAudioChannels:      1,
		serverAudioFrameDuration: 60,

		ctx: ctx,

		headers: make(map[string]string),
	}

	for key, values := range req.Header {
		if len(values) > 0 {
			handler.headers[key] = values[0] // Take the first value
		}
		if key == "Device-Id" {
			handler.deviceID = values[0] // Device ID
		}
		if key == "Client-Id" {
			handler.clientId = values[0] // Client ID
		}
		if key == "Session-Id" {
			handler.sessionID = values[0] // Session ID
		}
		if key == "Transport-Type" {
			handler.transportType = values[0] // Transport type
		}
		logger.Debug("[HTTP] [Header %s] %s", key, values[0])
	}

	if handler.sessionID == "" {
		if handler.deviceID == "" {
			handler.sessionID = uuid.New().String() // If no device ID, generate new session ID
		} else {
			handler.sessionID = "device-" + strings.Replace(handler.deviceID, ":", "_", -1)
		}
	}

	// Correctly set providers
	if providerSet != nil {
		handler.providers.asr = providerSet.ASR
		handler.providers.llm = providerSet.LLM
		handler.providers.tts = providerSet.TTS
		handler.providers.vlllm = providerSet.VLLLM
		handler.mcpManager = providerSet.MCP
	}
	handler.checkDeviceInfo()
	agent, prompt := handler.InitWithAgent()
	handler.checkASRProvider(agent, config)   // Check ASR provider
	handler.checkTTSProvider(agent, config)   // Check TTS provider
	handler.checkLLMProvider(agent, config)   // Check if LLM provider matches
	handler.checkVLLLMProvider(agent, config) // Check VLLLM provider

	handler.quickReplyCache = utils.NewQuickReplyCache(handler.ttsProviderName, handler.voiceName)

	// Initialize dialogue manager
	handler.dialogueManager = chat.NewDialogueManager(handler.logger, nil)
	handler.dialogueManager.SetSystemMessage(prompt)
	handler.functionRegister = function.NewFunctionRegistry()
	handler.initMCPResultHandlers()

	return handler
}

func (h *ConnectionHandler) InitWithAgent() (*models.Agent, string) {
	// Get Agent by agentID
	var agent *models.Agent = nil
	var err error
	prompt := h.config.DefaultPrompt
	if h.agentID != 0 {
		// No transaction needed here
		agent, err = database.GetAgentByID(database.GetDB(), h.agentID)
		if err != nil {
			h.LogError(fmt.Sprintf("Failed to get Agent: %v", err))
		}
		agentName := agent.Name
		prompt = agent.Prompt // Use Agent's Prompt
		if agentName != "" {
			if strings.Contains(prompt, "{{assistant_name}}") {
				prompt = strings.Replace(prompt, "{{assistant_name}}", agentName, -1)
			} else {
				prompt += "\n\nAssistant name: " + agentName
			}
		}

		if agent.Language != "" && agent.Language != "Mandarin" && agent.Language != "Chinese" {
			prompt += "\n\nAnswer the user's questions in " + agent.Language + "."
		}

		// Voice/TTS safety: keep responses speakable and avoid reading URLs aloud.
		// This reduces cases where RSS/news tool results contain raw links or Markdown links that get spoken by TTS.
		prompt += "\n\nImportant: Do NOT include any URLs (http/https), domains, or Markdown links like [text](url) in your responses. " +
			"If you need to reference a source, say a short phrase like \"detail on web\" without the link."

		if agent.EnabledTools != "" {
			toolsList := strings.Split(agent.EnabledTools, ",")
			// Trim spaces from each tool name
			h.enabledTools = make([]string, 0, len(toolsList))
			for _, tool := range toolsList {
				trimmed := strings.TrimSpace(tool)
				if trimmed != "" {
					h.enabledTools = append(h.enabledTools, trimmed)
				}
			}
		} else {
			h.enabledTools = []string{} // No filtering if empty
		}

		h.LogInfo(fmt.Sprintf("Allowed tools: %v", h.enabledTools))
		h.LogInfo(fmt.Sprintf("Using Agent %d's Prompt: %s", h.agentID, prompt))

	}

	// Also apply the same voice/TTS guideline even when using the default prompt (no agent).
	if agent == nil {
		prompt += "\n\nImportant: Do NOT include any URLs (http/https), domains, or Markdown links like [text](url) in your responses. " +
			"If you need to reference a source, say a short phrase like \"detail on web\" without the link."
	}
	return agent, prompt
}

func normalizeSpeakSpeed(speakSpeed int) int {
	if speakSpeed < 1 || speakSpeed > 3 {
		return 2
	}
	return speakSpeed
}

// speakSpeedToEdgeRate maps agent.speakSpeed (1=slow, 2=normal, 3=fast) to Edge TTS `rate` (e.g. "+20%").
func speakSpeedToEdgeRate(speakSpeed int) string {
	switch normalizeSpeakSpeed(speakSpeed) {
	case 1:
		return "-20%"
	case 2:
		return "+0%"
	case 3:
		return "+20%"
	default:
		return "+0%"
	}
}

func (h *ConnectionHandler) checkASRProvider(agent *models.Agent, config *configs.Config) {
	// Load user's ASR providers from database
	userID := database.AdminUserID
	allasr, err := database.GetProviderByTypeInternal("ASR", userID, false)
	if err == nil {
		for name, data := range allasr {
			var asrConfig configs.ASRConfig
			if err := json.Unmarshal([]byte(data), &asrConfig); err != nil {
				h.LogError(fmt.Sprintf("Failed to deserialize ASR provider %s config for user %d: %v", name, userID, err))
				continue
			}
			// Update config with ASR provider from database
			config.ASR[name] = asrConfig
		}
	} else {
		h.LogError(fmt.Sprintf("Failed to get ASR providers for user %d: %v", userID, err))
	}
	// Note: ASR provider instance is retrieved from pool at connection creation
	// To use a different ASR provider, you need to either:
	// 1. Restart server with updated SelectedModule["ASR"] config, or
	// 2. Implement dynamic ASR provider switching (more complex due to pool pattern)
	h.logger.Debug("ASR providers loaded from database: %d providers available", len(config.ASR))
}

func (h *ConnectionHandler) checkTTSProvider(agent *models.Agent, config *configs.Config) {
	h.ttsProviderName = "default" // Default TTS provider name
	h.voiceName = "default"
	if getter, ok := h.providers.tts.(ttsConfigGetter); ok {

		userID := database.AdminUserID
		alltts, err := database.GetProviderByTypeInternal("TTS", userID, false)
		if err == nil {
			for name, data := range alltts {

				cfg := configs.TTSConfig{}
				if err := json.Unmarshal([]byte(data), &cfg); err != nil {
					h.LogError(fmt.Sprintf("Failed to deserialize TTS provider %s config for user %d: %v", name, userID, err))
					continue
				}
				// h.LogInfo(fmt.Sprintf("User %d's TTS provider: %s, config: %v", userID, name, cfg))
				config.TTS[name] = cfg // Update config
			}
		} else {
			h.LogError(fmt.Sprintf("Failed to get TTS providers for user %d: %v", userID, err))
		}

		h.ttsProviderName = getter.Config().Type
		// Save initial pooled provider settings for restoration on Close()
		h.initialTTSType = getter.Config().Type
		h.initialVoice = getter.Config().Voice
		h.initialTTSRate = getter.Config().Rate
		// Get from agent config
		h.voiceName = getter.Config().Voice

		// Apply agent speak speed (Edge uses "+/-N%"). This is safe even if provider ignores Rate.
		if agent != nil && getter.Config().Type == "edge" {
			getter.Config().Rate = speakSpeedToEdgeRate(agent.SpeakSpeed)
		}

		if agent != nil && agent.Voice != "" {
			err, newVoice := h.providers.tts.SetVoice(agent.Voice) // Set TTS voice
			if err != nil {
				// Check if other TTS providers support this voice
				bChangeTTSSucc := false
				for name, cfg := range config.TTS {
					if bSupport, newVoice2, _ := tts.IsSupportedVoice(agent.Voice, cfg.SupportedVoices); bSupport {
						ttsCfg := &tts.Config{
							Name:            name,
							Type:            cfg.Type,
							OutputDir:       cfg.OutputDir,
							Voice:           newVoice2,
							Rate:            getter.Config().Rate,
							Format:          cfg.Format,
							SampleRate:      h.serverAudioSampleRate,
							AppID:           cfg.AppID,
							Token:           cfg.Token,
							Cluster:         cfg.Cluster,
							SupportedVoices: cfg.SupportedVoices,
						}
						newVoice = newVoice2
						newtts, err := tts.Create(cfg.Type, ttsCfg, false)
						if err == nil {
							h.providers.tts = newtts
							bChangeTTSSucc = true
							h.ttsProviderName = cfg.Type
							h.LogInfo(fmt.Sprintf("Switched TTS provider to: %s, voice name: %s, v:%s", name, agent.Voice, newVoice))
							break
						} else {
							h.LogError(fmt.Sprintf("Failed to create TTS provider: %v", err))
						}
					} else {
						h.LogInfo(fmt.Sprintf("Voice %s of Agent %d is not supported by TTS provider %s", agent.Voice, agent.ID, name))
					}
				}
				if !bChangeTTSSucc {
					h.LogError(fmt.Sprintf("Failed to set TTS voice to agent config: %v", err))
				} else {
					h.voiceName = newVoice
				}
			} else {
				h.voiceName = newVoice
			}
		}
	}
	h.logger.Info("Using TTS provider: %s, voice name: %s", h.ttsProviderName, h.voiceName)

}

func (h *ConnectionHandler) checkLLMProvider(agent *models.Agent, config *configs.Config) {
	if agent == nil {
		return
	}
	agentLLMName := agent.LLM
	// Get extra from agent
	apiKey := ""
	baseUrl := ""
	if agent.Extra != "" {
		// Parse Extra field
		var extra map[string]interface{}
		if err := json.Unmarshal([]byte(agent.Extra), &extra); err == nil {
			if key, ok := extra["api_key"].(string); ok {
				apiKey = key
			}
			if url, ok := extra["base_url"].(string); ok {
				baseUrl = url
			}
		} else {
			h.LogError(fmt.Sprintf("Agent %d Extra field format error: %v, err:%v", agent.ID, agent.Extra, err))
		}
	}
	// Check if handler.providers.llm type matches agent.LLM
	if getter, ok := h.providers.llm.(llmConfigGetter); ok {
		// Load user's private LLM config from database
		userID := database.AdminUserID
		llms, err := database.GetProviderByTypeInternal("LLM", userID, false)
		if err == nil {
			for name, data := range llms {

				cfg := configs.LLMConfig{}
				if err := json.Unmarshal([]byte(data), &cfg); err != nil {
					h.LogError(fmt.Sprintf("Failed to deserialize LLM provider %s config for user %d: %v", name, userID, err))
					continue
				}
				//h.LogInfo(fmt.Sprintf("User %d's LLM provider: %s, config: %v", userID, name, cfg))
				config.LLM[name] = cfg // Update config
			}
		} else {
			h.LogError(fmt.Sprintf("Failed to get LLM providers for user %d: %v", userID, err))
		}

		llmName := getter.Config().Name
		if llmName != agentLLMName {
			// Set LLM provider based on agent.LLM type
			if cfg, ok := config.LLM[agentLLMName]; !ok {
				h.LogError(fmt.Sprintf("LLM type %s for Agent %d does not exist", agentLLMName, h.agentID))
			} else {
				if apiKey != "" {
					cfg.APIKey = apiKey // Use Agent's API key
				}
				if baseUrl != "" {
					cfg.BaseURL = baseUrl // Use Agent's BaseURL
				}
				llmCfg := &llm.Config{
					Name:        agentLLMName,
					Type:        cfg.Type,
					ModelName:   cfg.ModelName,
					BaseURL:     cfg.BaseURL,
					APIKey:      cfg.APIKey,
					Temperature: cfg.Temperature,
					MaxTokens:   cfg.MaxTokens,
					TopP:        cfg.TopP,
					Extra:       cfg.Extra,
				}
				newllm, err := llm.Create(cfg.Type, llmCfg)
				if err != nil {
					h.LogError(fmt.Sprintf("Failed to create LLM provider: %v", err))
				} else {
					h.providers.llm = newllm
					h.LogInfo(fmt.Sprintf("Switched Agent %d's LLM provider to: %s", h.agentID, agentLLMName))
				}
			}
		} else {
			if apiKey != "" {
				getter.Config().APIKey = apiKey
			}
			if baseUrl != "" {
				getter.Config().BaseURL = baseUrl
			}
			h.LogInfo(fmt.Sprintf("Using Agent %d's LLM type: %s, BaseURL:%s", h.agentID, llmName, getter.Config().BaseURL))
		}
	}
}

func (h *ConnectionHandler) checkVLLLMProvider(agent *models.Agent, config *configs.Config) {
	// Load user's VLLLM providers from database
	userID := database.AdminUserID
	allvlllm, err := database.GetProviderByTypeInternal("VLLLM", userID, false)
	if err == nil {
		for name, data := range allvlllm {
			var vlllmConfig configs.VLLMConfig
			if err := json.Unmarshal([]byte(data), &vlllmConfig); err != nil {
				h.LogError(fmt.Sprintf("Failed to deserialize VLLLM provider %s config for user %d: %v", name, userID, err))
				continue
			}
			// Update config with VLLLM provider from database
			config.VLLLM[name] = vlllmConfig
		}
	} else {
		h.LogError(fmt.Sprintf("Failed to get VLLLM providers for user %d: %v", userID, err))
	}
	// Note: VLLLM provider instance is retrieved from pool at connection creation
	// To use a different VLLLM provider, you need to either:
	// 1. Restart server with updated SelectedModule["VLLLM"] config, or
	// 2. Implement dynamic VLLLM provider switching (more complex due to pool pattern)
	h.logger.Debug("VLLLM providers loaded from database: %d providers available", len(config.VLLLM))
}

func (h *ConnectionHandler) checkDeviceInfo() {
	h.agentID = 0 // Clear AgentID

	if h.deviceID == "" {
		h.LogError("Device ID not set, cannot check device binding status")
		return
	}
	device, err := database.FindDeviceByID(database.GetDB(), h.deviceID) // Ensure device exists
	if err == gorm.ErrRecordNotFound {
		h.LogError(fmt.Sprintf("Failed to find device: %v", err))
		return
	}
	if device != nil && device.Language != "" {
		h.deviceLanguage = device.Language
	}

	// Initialize userID and conversationID for conversation saving
	if device.UserID != nil {
		h.userID = *device.UserID
	} else {
		h.userID = database.AdminUserID // Fallback to admin user
	}

	// Generate conversation ID if saving conversations is enabled
	if h.config.SaveConversationWithAudio {
		h.conversationID = uuid.New().String()
		h.conversationAudioFiles = make([]string, 0)
		h.LogInfo(fmt.Sprintf("[Conversation] Saving enabled - agentID=%d, userID=%d, conversationID=%s, audioDir=%s", h.agentID, h.userID, h.conversationID, h.config.ConversationAudioDir))
	} else {
		h.LogDebug(fmt.Sprintf("[Conversation] Saving disabled - SaveConversationWithAudio=%v", h.config.SaveConversationWithAudio))
	}

	if device.AgentID != nil {
		h.agentID = *device.AgentID // Get AgentID bound to device
	} else {
		// Query current agent list and bind to first agent
		// First try to find agents belonging to the device's user
		var agents []models.Agent
		var err error
		if device.UserID != nil {
			agents, err = database.ListAgentsByUser(database.GetDB(), *device.UserID)
			if err != nil {
				h.LogError(fmt.Sprintf("Failed to query agents for user %d: %v", *device.UserID, err))
				// Fall through to try admin agents
			}
		}
		// If no agents found for user, fall back to admin's agents
		if len(agents) == 0 {
			agents, err = database.ListAgentsByUser(database.GetDB(), database.AdminUserID)
			if err != nil {
				h.LogError(fmt.Sprintf("Failed to query agents: %v", err))
				return
			}
		}
		if len(agents) > 0 {
			h.agentID = agents[0].ID
			device.AgentID = &h.agentID
			err = database.UpdateDevice(database.GetDB(), device)
			if err != nil {
				h.LogError(fmt.Sprintf("Failed to update agent bound to device: %v", err))
				return
			}
		} else {
			h.agentID = 0 // Set to 0 if not bound
		}
	}

	h.LogInfo(fmt.Sprintf("Device binding status: AgentID=%d", h.agentID))
}

func (h *ConnectionHandler) SetTaskCallback(callback func(func(*ConnectionHandler)) func()) {
	h.safeCallbackFunc = callback
}

func (h *ConnectionHandler) SubmitTask(taskType string, params map[string]interface{}) {
	_task, id := task.NewTask(h.ctx, "", params)
	h.LogInfo(fmt.Sprintf("Submit task: %s, ID: %s, params: %v", _task.Type, id, params))
	// Create safe callback for task completion
	var taskCallback func(result interface{})
	if h.safeCallbackFunc != nil {
		taskCallback = func(result interface{}) {
			fmt.Print("Task completion callback: ")
			safeCallback := h.safeCallbackFunc(func(handler *ConnectionHandler) {
				// Handle task completion logic
				handler.handleTaskComplete(_task, id, result)
			})
			// Execute safe callback
			if safeCallback != nil {
				safeCallback()
			}
		}
	}
	cb := task.NewCallBack(taskCallback)
	_task.Callback = cb
	h.taskMgr.SubmitTask(h.sessionID, _task)
}

func (h *ConnectionHandler) handleTaskComplete(task *task.Task, id string, result interface{}) {
	h.LogInfo(fmt.Sprintf("Task %s completed, ID: %s, %v", task.Type, id, result))
}

func (h *ConnectionHandler) LogInfo(msg string) {
	if h.logger != nil {
		h.logger.Info(msg, map[string]interface{}{
			"device": h.deviceID,
		})
	}
}
func (h *ConnectionHandler) LogDebug(msg string) {
	if h.logger != nil {
		h.logger.Debug(msg, map[string]interface{}{
			"device": h.deviceID,
		})
	}
}
func (h *ConnectionHandler) LogError(msg string) {
	if h.logger != nil {
		h.logger.Error(msg, map[string]interface{}{
			"device": h.deviceID,
		})
	}
}

// Handle handles WebSocket connection
func (h *ConnectionHandler) Handle(conn Connection) {
	defer conn.Close()

	h.conn = conn

	// Start message processing goroutines
	go h.processClientAudioMessagesCoroutine() // Add client audio message processing goroutine
	go h.processClientTextMessagesCoroutine()  // Add client text message processing goroutine
	go h.processTTSQueueCoroutine()            // Add TTS queue processing goroutine
	go h.sendAudioMessageCoroutine()           // Add audio message sending goroutine

	// Optimized MCP manager handling
	if h.mcpManager == nil {
		h.LogError("No MCP manager available")
		return

	} else {
		h.LogInfo("[MCP] [Manager] Using resource pool for fast connection binding")
		// Pooled manager is pre-initialized, only need to bind connection
		params := map[string]interface{}{
			"session_id": h.sessionID,
			"vision_url": h.config.Web.VisionURL,
			"device_id":  h.deviceID,
			"client_id":  h.clientId,
			"token":      h.config.Server.Token,
			"user_id":    h.userID,
			"agent_id":   h.agentID,
		}
		if err := h.mcpManager.BindConnection(conn, h.functionRegister, params); err != nil {
			h.LogError(fmt.Sprintf("Failed to bind MCP manager connection: %v", err))
			return
		}
		// No need to reinitialize server, only ensure connection-related services are working
		h.LogInfo("[MCP] [Binding] Connection binding completed, skipping duplicate initialization")
	}

	// Main message loop
	for {
		select {
		case <-h.stopChan:
			return
		default:
			messageType, message, err := conn.ReadMessage(h.stopChan)
			if err != nil {
				h.LogError(fmt.Sprintf("Failed to read message: %v, exiting main message loop", err))
				return
			}

			if err := h.handleMessage(messageType, message); err != nil {
				h.LogError(fmt.Sprintf("Failed to handle message: %v", err))
			}
		}
	}
}

// processClientTextMessagesCoroutine handles text message queue
func (h *ConnectionHandler) processClientTextMessagesCoroutine() {
	for {
		select {
		case <-h.stopChan:
			return
		case text := <-h.clientTextQueue:
			if err := h.processClientTextMessage(context.Background(), text); err != nil {
				h.LogError(fmt.Sprintf("Failed to process text data: %v", err))
			}
		}
	}
}

// processClientAudioMessagesCoroutine handles audio message queue
func (h *ConnectionHandler) processClientAudioMessagesCoroutine() {
	for {
		select {
		case <-h.stopChan:
			return
		case audioData := <-h.clientAudioQueue:
			if h.closeAfterChat {
				continue
			}
			// Accumulate user audio for conversation saving
			if h.config.SaveConversationWithAudio {
				h.currentUserAudioBuffer = append(h.currentUserAudioBuffer, audioData...)
				h.userAudioRound = h.talkRound
			}
			if err := h.providers.asr.AddAudio(audioData); err != nil {
				// Get ASR provider information for better error context
				asrProviderName := "unknown"
				asrProviderType := "unknown"
				if h.providers.asr != nil {
					if getter, ok := h.providers.asr.(asrConfigGetter); ok {
						if config := getter.Config(); config != nil {
							asrProviderName = config.Name
							asrProviderType = config.Type
						}
					}
				}
				h.LogError(fmt.Sprintf("[ASR] [%s/%s] Failed to process audio data (size: %d bytes): %v",
					asrProviderName, asrProviderType, len(audioData), err))
			}
		}
	}
}

func (h *ConnectionHandler) sendAudioMessageCoroutine() {
	for {
		select {
		case <-h.stopChan:
			return
		case task := <-h.audioMessagesQueue:
			h.sendAudioMessage(task.filepath, task.text, task.textIndex, task.round)
		}
	}
}

// OnAsrResult implements AsrEventListener interface
// Returns true to stop voice recognition, returns false to continue
func (h *ConnectionHandler) OnAsrResult(result string, isFinalResult bool) bool {
	//h.LogInfo(fmt.Sprintf("[%s] ASR recognition result: %s", h.clientListenMode, result))
	if h.providers.asr.GetSilenceCount() >= 2 {
		h.LogInfo("[ASR] [Silence detection] Twice in a row, ending conversation")
		h.closeAfterChat = true // If silent twice in a row, end conversation
		result = "[SILENCE_TIMEOUT] User has not spoken for a long time, please end the conversation politely"
	}

	// Save user command with audio when we have a final result
	if h.config.SaveConversationWithAudio && isFinalResult && result != "" {
		h.LogInfo(fmt.Sprintf("[Conversation] Saving user message: agentID=%d, conversationID=%s, userID=%d", h.agentID, h.conversationID, h.userID))

		// Save audio file and database in parallel using goroutines
		audioChan := make(chan string, 1)

		// Save audio file in a goroutine (non-blocking)
		go func() {
			audioPath := ""
			if len(h.currentUserAudioBuffer) > 0 {
				audioPath = h.saveUserAudioForConversation()
				h.LogInfo(fmt.Sprintf("[Conversation] Saved user audio: %s", audioPath))
			} else {
				h.LogDebug("[Conversation] No user audio buffer to save")
			}
			audioChan <- audioPath
		}()

		// Save to database in parallel (non-blocking)
		// We'll get the audio path from the channel, but don't wait for it if it's taking too long
		go func() {
			// Wait for audio path with a timeout (max 5 seconds)
			audioPath := ""
			select {
			case audioPath = <-audioChan:
				// Got audio path
			case <-time.After(5 * time.Second):
				// Timeout - proceed without audio path
				h.LogError("[Conversation] Audio save timeout, proceeding without audio path")
			}

			// Save user message to database
			if audioPath != "" || result != "" {
				h.saveUserMessageToConversation(result, audioPath)
			} else {
				h.LogDebug("[Conversation] Skipping save: no audio path and empty result")
			}
		}()
	} else {
		if !h.config.SaveConversationWithAudio {
			h.LogDebug("[Conversation] SaveConversationWithAudio is disabled")
		}
		if !isFinalResult {
			h.LogDebug("[Conversation] Not final result, skipping save")
		}
		if result == "" {
			h.LogDebug("[Conversation] Empty result, skipping save")
		}
	}

	if h.clientListenMode == "auto" {
		if result == "" {
			return false
		}
		h.LogInfo(fmt.Sprintf("[ASR] [Recognition result %s/%s]", h.clientListenMode, result))
		h.handleChatMessage(context.Background(), result)
		return true
	} else if h.clientListenMode == "manual" {
		h.client_asr_text += result
		if isFinalResult {
			h.handleChatMessage(context.Background(), h.client_asr_text)
			return true
		}
		return false
	} else if h.clientListenMode == "realtime" {
		if result == "" {
			return false
		}
		h.stopServerSpeak()
		h.providers.asr.Reset() // Reset ASR state for next recognition
		h.LogInfo(fmt.Sprintf("[ASR] [Recognition result %s/%s]", h.clientListenMode, result))
		h.handleChatMessage(context.Background(), result)
		return true
	}
	return false
}

// clientAbortChat handles abort messages
func (h *ConnectionHandler) clientAbortChat() error {
	h.LogInfo("[Client] [Abort message] Received, stopping voice recognition")
	h.stopServerSpeak()
	h.sendTTSMessage("stop", "", 0)
	h.clearSpeakStatus()
	return nil
}

func (h *ConnectionHandler) QuitIntent(text string) bool {
	//CMD_exit read exit commands from config
	exitCommands := h.config.CMDExit
	if exitCommands == nil {
		return false
	}
	cleand_text := utils.RemoveAllPunctuation(text) // Remove punctuation to ensure accurate matching
	// Check if exit command is present
	for _, cmd := range exitCommands {
		h.logger.Debug(fmt.Sprintf("Checking exit command: %s,%s", cmd, cleand_text))
		//Check if equal
		if cleand_text == cmd {
			h.LogInfo("[Client] [Exit intent] Received, preparing to end conversation")
			h.Close() // Directly close connection
			return true
		}
	}
	return false
}

func (h *ConnectionHandler) quickReplyWakeUpWords(text string) bool {
	// Check if wake-up word is present
	if !h.config.QuickReply || h.talkRound != 1 {
		return false
	}
	if !utils.IsWakeUpWord(text) {
		return false
	}

	repalyWords := h.config.QuickReplyWords
	reply_text := utils.RandomSelectFromArray(repalyWords)
	h.tts_last_text_index = 1 // Reset text index
	h.SpeakAndPlay(reply_text, 1, h.talkRound)

	return true
}

// handleChatMessage handles chat messages
func (h *ConnectionHandler) handleChatMessage(ctx context.Context, text string) error {
	if text == "" {
		h.logger.Warn("Received empty chat message, ignoring")
		h.clientAbortChat()
		return fmt.Errorf("Chat message is empty")
	}

	if h.QuitIntent(text) {
		return fmt.Errorf("User requested to exit conversation")
	}

	// Increment dialogue round
	h.talkRound++
	h.roundStartTime = time.Now()
	currentRound := h.talkRound
	// Clear user audio buffer for new round
	if h.config.SaveConversationWithAudio {
		h.currentUserAudioBuffer = make([]byte, 0)
	}
	h.LogInfo(fmt.Sprintf("[Dialogue] [Round %d] Starting new dialogue round", currentRound))

	// Normal text message processing flow
	// Send stt message immediately
	err := h.sendSTTMessage(text)
	if err != nil {
		h.LogError(fmt.Sprintf("Failed to send STT message: %v", err))
		return fmt.Errorf("Failed to send STT message: %v", err)
	}

	// Send tts start status
	if err := h.sendTTSMessage("start", "", 0); err != nil {
		h.LogError(fmt.Sprintf("Failed to send TTS start status: %v", err))
		return fmt.Errorf("Failed to send TTS start status: %v", err)
	}

	// Send thinking state emotion
	if err := h.sendEmotionMessage("thinking"); err != nil {
		h.LogError(fmt.Sprintf("Failed to send thinking state emotion message: %v", err))
		return fmt.Errorf("Failed to send emotion message: %v", err)
	}

	h.LogInfo(fmt.Sprintf("[Chat] [Message %s]", text))

	if h.quickReplyWakeUpWords(text) {
		return nil
	}

	// Add user message to dialogue history
	h.dialogueManager.Put(chat.Message{
		Role:    "user",
		Content: text,
	})

	return h.genResponseByLLM(ctx, h.dialogueManager.GetLLMDialogue(), currentRound)
}

func (h *ConnectionHandler) genResponseByLLM(ctx context.Context, messages []providers.Message, round int) error {
	defer func() {
		if r := recover(); r != nil {
			h.LogError(fmt.Sprintf("genResponseByLLM panic occurred: %v", r))
			errorMsg := "Sorry, an error occurred while processing your request"
			h.tts_last_text_index = 1 // Reset text index
			h.SpeakAndPlay(errorMsg, 1, round)
		}
	}()

	llmStartTime := time.Now()
	//h.logger.Info("Starting LLM response generation, round:%d ", round)
	for _, msg := range messages {
		_ = msg
		//msg.Print()
	}
	// Use LLM to generate response
	// Filter tools based on agent's enabledTools
	var tools []openai.Tool
	if len(h.enabledTools) > 0 {
		// Use filter to only include enabled tools
		tools = h.functionRegister.GetFunctionByFilter(h.enabledTools)
	} else {
		// No filter - include all tools
		tools = h.functionRegister.GetAllFunctions()
	}
	responses, err := h.providers.llm.ResponseWithFunctions(ctx, h.sessionID, messages, tools)
	if err != nil {
		return fmt.Errorf("LLM failed to generate response: %v", err)
	}

	// Process response
	var responseMessage []string
	processedChars := 0
	textIndex := 0

	atomic.StoreInt32(&h.serverVoiceStop, 0)

	// Process streaming response
	toolCallFlag := false
	functionName := ""
	functionID := ""
	functionArguments := ""
	contentArguments := ""

	for response := range responses {
		content := response.Content
		toolCall := response.ToolCalls

		if response.Error != "" {
			h.LogError(fmt.Sprintf("LLM response error: %s", response.Error))
			errorMsg := "Sorry, the service is temporarily unavailable, please try again later"
			h.tts_last_text_index = 1 // Reset text index
			h.SpeakAndPlay(errorMsg, 1, round)
			return fmt.Errorf("LLM response error: %s", response.Error)
		}

		if content != "" {
			// Accumulate content_arguments
			contentArguments += content
		}

		if !toolCallFlag && strings.HasPrefix(contentArguments, "<tool_call>") {
			toolCallFlag = true
		}

		if len(toolCall) > 0 {
			toolCallFlag = true
			if toolCall[0].ID != "" {
				functionID = toolCall[0].ID
			}
			if toolCall[0].Function.Name != "" {
				functionName = toolCall[0].Function.Name
			}
			if toolCall[0].Function.Arguments != "" {
				functionArguments += toolCall[0].Function.Arguments
			}
		}

		if content != "" {
			if strings.Contains(content, "Service response abnormal") {
				h.LogError(fmt.Sprintf("LLM service abnormality detected: %s", content))
				errorMsg := "Sorry, LLM service is temporarily unavailable, please try again later"
				h.tts_last_text_index = 1 // Reset text index
				h.SpeakAndPlay(errorMsg, 1, round)
				return fmt.Errorf("LLM service abnormality")
			}

			if toolCallFlag {
				continue
			}

			responseMessage = append(responseMessage, content)
			// Process segmentation
			fullText := utils.JoinStrings(responseMessage)
			if len(fullText) <= processedChars {
				h.logger.Warn(fmt.Sprintf("Text processing abnormality: fullText length=%d, processedChars=%d", len(fullText), processedChars))
				continue
			}
			currentText := fullText[processedChars:]

			// Split by punctuation
			if segment, charsCnt := utils.SplitAtLastPunctuation(currentText); charsCnt > 0 {
				textIndex++
				segment = strings.TrimSpace(segment)
				if textIndex == 1 {
					now := time.Now()
					llmSpentTime := now.Sub(llmStartTime)
					h.LogInfo(fmt.Sprintf("[LLM] [Response %s/%d] First sentence: %s", llmSpentTime, round, segment))
				} else {
					h.LogInfo(fmt.Sprintf("[LLM] [Segment %d/%d] %s", textIndex, round, segment))
				}
				h.tts_last_text_index = textIndex
				err := h.SpeakAndPlay(segment, textIndex, round)
				if err != nil {
					h.LogError(fmt.Sprintf("Failed to play LLM response segment: %v", err))
				}
				processedChars += charsCnt
			}
		}
	}

	if toolCallFlag {
		bHasError := false
		if functionID == "" {
			a := utils.Extract_json_from_string(contentArguments)
			if a != nil {
				functionName = a["name"].(string)
				argumentsJson, err := json.Marshal(a["arguments"])
				if err != nil {
					h.LogError(fmt.Sprintf("Failed to parse function call arguments: %v", err))
				}
				functionArguments = string(argumentsJson)
				functionID = uuid.New().String()
			} else {
				bHasError = true
			}
			if bHasError {
				h.LogError(fmt.Sprintf("Failed to parse function call arguments: %v", err))
			}
		}
		if !bHasError {
			// Clear responseMessage
			responseMessage = []string{}
			arguments := make(map[string]interface{})
			if err := json.Unmarshal([]byte(functionArguments), &arguments); err != nil {
				h.LogError(fmt.Sprintf("Failed to parse function call arguments: %v", err))
			}
			functionCallData := map[string]interface{}{
				"id":        functionID,
				"name":      functionName,
				"arguments": functionArguments,
			}
			h.LogInfo(fmt.Sprintf("Function call: %v", arguments))
			if h.mcpManager.IsMCPTool(functionName) {
				// Handle MCP function call
				result, err := h.mcpManager.ExecuteTool(ctx, functionName, arguments)
				if err != nil {
					h.LogError(fmt.Sprintf("MCP function call failed: %v", err))
					if result == nil {
						result = "MCP tool call failed"
					}
				}
				// Check if result is types.ActionResponse type
				if actionResult, ok := result.(types.ActionResponse); ok {
					h.handleFunctionResult(actionResult, functionCallData, textIndex)
				} else {
					h.LogInfo(fmt.Sprintf("MCP function call result: %v", result))
					actionResult := types.ActionResponse{
						Action: types.ActionTypeReqLLM, // Action type
						Result: result,                 // Result produced by action
					}
					h.handleFunctionResult(actionResult, functionCallData, textIndex)
				}

			} else {
				// Handle normal function call
				//h.functionRegister.CallFunction(functionName, functionCallData)
			}
		}
	}

	// Process remaining text
	fullResponse := utils.JoinStrings(responseMessage)
	if len(fullResponse) > processedChars {
		remainingText := fullResponse[processedChars:]
		if remainingText != "" {
			textIndex++
			h.LogInfo(fmt.Sprintf("[LLM] [Segment remaining text %d/%d] %s", textIndex, round, remainingText))
			h.tts_last_text_index = textIndex
			h.SpeakAndPlay(remainingText, textIndex, round)
		}
	} else {
		h.logger.Debug("No remaining text to process: fullResponse length=%d, processedChars=%d", len(fullResponse), processedChars)
	}

	// Analyze response and send corresponding emotion
	content := utils.JoinStrings(responseMessage)

	// Add assistant response to dialogue history
	if !toolCallFlag {
		h.dialogueManager.Put(chat.Message{
			Role:    "assistant",
			Content: content,
		})
		// Save assistant message to conversation (text only, no audio)
		if h.config.SaveConversationWithAudio {
			h.LogInfo(fmt.Sprintf("[Conversation] Saving assistant message: agentID=%d, conversationID=%s", h.agentID, h.conversationID))
			h.saveAssistantMessageToConversation(content)
		}
	}

	return nil
}

func (h *ConnectionHandler) addToolCallMessage(toolResultText string, functionCallData map[string]interface{}) {

	functionID := functionCallData["id"].(string)
	functionName := functionCallData["name"].(string)
	functionArguments := functionCallData["arguments"].(string)
	h.LogInfo(fmt.Sprintf("Function call result: %s", toolResultText))
	h.LogInfo(fmt.Sprintf("Function call parameters: %s", functionArguments))
	h.LogInfo(fmt.Sprintf("Function call name: %s", functionName))
	h.LogInfo(fmt.Sprintf("Function call ID: %s", functionID))

	// Add assistant message with tool_calls
	h.dialogueManager.Put(chat.Message{
		Role: "assistant",
		ToolCalls: []types.ToolCall{{
			ID: functionID,
			Function: types.FunctionCall{
				Arguments: functionArguments,
				Name:      functionName,
			},
			Type:  "function",
			Index: 0,
		}},
	})

	// Add tool message
	toolCallID := functionID
	if toolCallID == "" {
		toolCallID = uuid.New().String()
	}
	h.dialogueManager.Put(chat.Message{
		Role:       "tool",
		ToolCallID: toolCallID,
		Content:    toolResultText,
	})
}

func (h *ConnectionHandler) handleFunctionResult(result types.ActionResponse, functionCallData map[string]interface{}, textIndex int) {
	switch result.Action {
	case types.ActionTypeError:
		h.LogError(fmt.Sprintf("Function call error: %v", result.Result))
	case types.ActionTypeNotFound:
		h.LogError(fmt.Sprintf("Function not found: %v", result.Result))
	case types.ActionTypeNone:
		h.LogInfo(fmt.Sprintf("Function call no action: %v", result.Result))
	case types.ActionTypeResponse:
		h.LogInfo(fmt.Sprintf("Function call direct reply: %v", result.Response))
		h.SystemSpeak(result.Response.(string))
	case types.ActionTypeCallHandler:
		resultStr := h.handleMCPResultCall(result)
		h.addToolCallMessage(resultStr, functionCallData)
	case types.ActionTypeReqLLM:
		h.LogInfo(fmt.Sprintf("Request LLM after function call: %v", result.Result))
		text, ok := result.Result.(string)
		if ok && len(text) > 0 {
			h.addToolCallMessage(text, functionCallData)
			h.genResponseByLLM(context.Background(), h.dialogueManager.GetLLMDialogue(), h.talkRound)

		} else {
			h.LogError(fmt.Sprintf("Failed to parse function call result: %v", result.Result))
			// Send error message
			errorMessage := fmt.Sprintf("Failed to parse function call result %v", result.Result)
			h.SystemSpeak(errorMessage)
		}
	}
}

func (h *ConnectionHandler) SystemSpeak(text string) error {
	if text == "" {
		h.logger.Warn("SystemSpeak received empty text, cannot synthesize speech")
		return errors.New("Received empty text, cannot synthesize speech")
	}
	texts := utils.SplitByPunctuation(text)
	index := 0
	for _, item := range texts {
		index++
		h.tts_last_text_index = index // Reset text index
		h.SpeakAndPlay(item, index, h.talkRound)
	}
	return nil
}

// isNeedAuth checks if authentication is needed
func (h *ConnectionHandler) isNeedAuth() bool {
	return !h.isDeviceVerified
}

// processTTSQueueCoroutine processes TTS queue
func (h *ConnectionHandler) processTTSQueueCoroutine() {
	for {
		select {
		case <-h.stopChan:
			return
		case task := <-h.ttsQueue:
			h.processTTSTask(task.text, task.textIndex, task.round)
		}
	}
}

// Server interrupts speech
func (h *ConnectionHandler) stopServerSpeak() {
	h.LogInfo("[Server] [Voice] Stop speaking")
	atomic.StoreInt32(&h.serverVoiceStop, 1)
	h.cleanTTSAndAudioQueue(false)
}

func (h *ConnectionHandler) deleteAudioFileIfNeeded(filepath string, reason string) {
	if !h.config.DeleteAudio || filepath == "" {
		return
	}

	// Check if it's a quick reply cache file, if so don't delete
	if h.quickReplyCache != nil && h.quickReplyCache.IsCachedFile(filepath) {
		h.LogInfo(fmt.Sprintf(reason+" Skip deleting cached audio file: %s", filepath))
		return
	}

	// Check if it's a music file, if so don't delete
	if utils.IsMusicFile(filepath) {
		h.LogInfo(fmt.Sprintf(reason+" Skip deleting music file: %s", filepath))
		return
	}

	// Delete non-cached audio file
	if err := os.Remove(filepath); err != nil {
		h.LogError(fmt.Sprintf(reason+" Failed to delete audio file: %v", err))
	} else {
		h.logger.Debug(fmt.Sprintf(reason+" Deleted audio file: %s", filepath))
	}
}

// processTTSTask processes a single TTS task
func (h *ConnectionHandler) processTTSTask(text string, textIndex int, round int) {
	filepath := ""
	defer func() {
		h.audioMessagesQueue <- struct {
			filepath  string
			text      string
			round     int
			textIndex int
		}{filepath, text, round, textIndex}
	}()

	if utils.IsQuickReplyHit(text, h.config.QuickReplyWords) {
		// Try to find audio file from cache
		if cachedFile := h.quickReplyCache.FindCachedAudio(text); cachedFile != "" {
			h.LogInfo(fmt.Sprintf("[TTS] [Cache] Using quick reply audio file=%s", cachedFile))
			filepath = cachedFile
			return
		}
	}
	ttsStartTime := time.Now()
	// Filter emojis
	text = utils.RemoveAllEmoji(text)
	// Remove parentheses and their contents (e.g., (speed burst), (suddenly whispering), etc.)
	text = utils.RemoveParentheses(text)
	// Remove raw URLs to avoid reading them aloud
	text = utils.RemoveURLs(text)

	if text == "" {
		h.logger.Warn(fmt.Sprintf("[TTS] [Warning] Received empty text index=%d", textIndex))
		return
	}

	// Generate speech file
	filepath, err := h.providers.tts.ToTTS(text)
	if err != nil {
		h.LogError(fmt.Sprintf("TTS conversion failed:text(%s) %v", text, err))
		return
	} else {
		h.logger.Debug(fmt.Sprintf("TTS conversion successful: text(%s), index(%d) %s", text, textIndex, filepath))
		// If it's a quick reply word, save to cache
		if utils.IsQuickReplyHit(text, h.config.QuickReplyWords) {
			if err := h.quickReplyCache.SaveCachedAudio(text, filepath); err != nil {
				h.LogError(fmt.Sprintf("Failed to save quick reply audio: %v", err))
			} else {
				h.LogInfo(fmt.Sprintf("[TTS] [Cache] Successfully cached quick reply audio text=%s", text))
			}
		}
	}
	if atomic.LoadInt32(&h.serverVoiceStop) == 1 { // Server voice stop
		h.LogInfo(fmt.Sprintf("processTTSTask server voice stopped, no longer sending audio data: %s", text))
		// When server voice stops, delete generated audio file based on config
		h.deleteAudioFileIfNeeded(filepath, "When server voice stopped")
		return
	}

	if textIndex == 1 {
		now := time.Now()
		ttsSpentTime := now.Sub(ttsStartTime)
		h.logger.Debug(fmt.Sprintf("TTS conversion time: %s, text: %s, index: %d", ttsSpentTime, text, textIndex))
	}

}

// speakAndPlay synthesizes and plays speech
func (h *ConnectionHandler) SpeakAndPlay(text string, textIndex int, round int) error {
	defer func() {
		// Add task to queue without blocking current flow
		h.ttsQueue <- struct {
			text      string
			round     int
			textIndex int
		}{text, round, textIndex}
	}()

	originText := text // Save original text for logging
	text = utils.RemoveAllEmoji(text)
	text = utils.RemoveMarkdownSyntax(text) // Remove Markdown syntax
	if text == "" {
		h.logger.Warn("SpeakAndPlay received empty text, cannot synthesize speech, %d, text:%s.", textIndex, originText)
		return errors.New("Received empty text, cannot synthesize speech")
	}

	if atomic.LoadInt32(&h.serverVoiceStop) == 1 { // Server voice stop
		h.LogInfo(fmt.Sprintf("speakAndPlay server voice stopped, no longer sending audio data: %s", text))
		text = ""
		return errors.New("Server voice has stopped, cannot synthesize speech")
	}

	if len(text) > 255 {
		h.logger.Warn(fmt.Sprintf("Text too long, exceeds 255 character limit, truncating for speech synthesis: %s", text))
		text = text[:255] // Truncate text
	}

	// Save assistant message to conversation (text only, no audio)
	// Only save on first text segment to avoid duplicates
	if h.config.SaveConversationWithAudio && textIndex == 1 {
		// We'll save the full response later in genResponseByLLM, but for now save this segment
		// Actually, let's save it in processTTSTask after we have the full text
	}

	return nil
}

func (h *ConnectionHandler) clearSpeakStatus() {
	h.LogInfo("[Server] [Speaking status] Cleared")
	h.tts_last_text_index = -1
	h.providers.asr.Reset() // Reset ASR state
}

func (h *ConnectionHandler) closeOpusDecoder() {
	if h.opusDecoder != nil {
		if err := h.opusDecoder.Close(); err != nil {
			h.LogError(fmt.Sprintf("Failed to close Opus decoder: %v", err))
		}
		h.opusDecoder = nil
	}
}

func (h *ConnectionHandler) cleanTTSAndAudioQueue(bClose bool) error {
	msgPrefix := ""
	if bClose {
		msgPrefix = "Connection closing, "
	}
	// Stop TTS tasks, no longer add text to TTS queue, clear ttsQueue
	for {
		select {
		case task := <-h.ttsQueue:
			h.LogInfo(fmt.Sprintf(msgPrefix+"Discarding a TTS task: %s", task.text))
		default:
			// Queue cleared, exit loop
			h.LogInfo(msgPrefix + "ttsQueue cleared, stop processing TTS tasks, preparing to clear audio queue")
			goto clearAudioQueue
		}
	}

clearAudioQueue:
	// Stop audioMessagesQueue sending, clear audio data in queue
	for {
		select {
		case task := <-h.audioMessagesQueue:
			h.LogInfo(fmt.Sprintf(msgPrefix+"Discarding an audio task: %s", task.text))
			// Delete discarded audio file based on config
			h.deleteAudioFileIfNeeded(task.filepath, msgPrefix+"When discarding audio task")
		default:
			// Queue cleared, exit loop
			h.LogInfo(msgPrefix + "audioMessagesQueue cleared, stop processing audio tasks")
			return nil
		}
	}
}

// Close cleans up resources
func (h *ConnectionHandler) Close() {
	h.closeOnce.Do(func() {
		close(h.stopChan)

		h.closeOpusDecoder()
		if h.providers.tts != nil {
			// Restore pooled provider config to avoid leaking per-agent settings across connections
			if getter, ok := h.providers.tts.(ttsConfigGetter); ok {
				// Only restore when the provider wasn't swapped to a different implementation during the session.
				if getter.Config().Type == h.initialTTSType {
					getter.Config().Rate = h.initialTTSRate
				}
			}
			if h.initialVoice != "" {
				// Restore initial voice only when it's non-empty (SetVoice rejects empty strings).
				// If the provider was swapped, this is best-effort and may be ignored by the provider.
				h.providers.tts.SetVoice(h.initialVoice) // Restore initial voice
			}
		}
		if h.providers.asr != nil {
			h.providers.asr.ResetSilenceCount() // Reset silence count
			if err := h.providers.asr.Reset(); err != nil {
				h.LogError(fmt.Sprintf("Failed to reset ASR state: %v", err))
			}
			if err := h.providers.asr.CloseConnection(); err != nil {
				h.LogError(fmt.Sprintf("Failed to disconnect ASR state: %v", err))
			}
		}
		h.cleanTTSAndAudioQueue(true)
	})
}

// genResponseByVLLM uses VLLLM to process messages containing images
func (h *ConnectionHandler) genResponseByVLLM(ctx context.Context, messages []providers.Message, imageData image.ImageData, text string, round int) error {
	h.logger.Info("Starting VLLLM response generation %v", map[string]interface{}{
		"text":          text,
		"has_url":       imageData.URL != "",
		"has_data":      imageData.Data != "",
		"format":        imageData.Format,
		"message_count": len(messages),
	})

	// Use VLLLM to process image and text
	responses, err := h.providers.vlllm.ResponseWithImage(ctx, h.sessionID, messages, imageData, text)
	if err != nil {
		h.LogError(fmt.Sprintf("VLLLM response generation failed, trying to fall back to regular LLM: %v", err))
		// Fallback strategy: only use text part to call regular LLM
		fallbackText := fmt.Sprintf("User sent an image and asked: %s (Note: Currently unable to process image, can only answer based on text)", text)
		fallbackMessages := append(messages, providers.Message{
			Role:    "user",
			Content: fallbackText,
		})
		return h.genResponseByLLM(ctx, fallbackMessages, round)
	}

	// Process VLLLM streaming response
	var responseMessage []string
	processedChars := 0
	textIndex := 0

	atomic.StoreInt32(&h.serverVoiceStop, 0)

	for response := range responses {
		if response == "" {
			continue
		}

		responseMessage = append(responseMessage, response)
		// Process segmentation
		fullText := utils.JoinStrings(responseMessage)
		currentText := fullText[processedChars:]

		// Split by punctuation
		if segment, chars := utils.SplitAtLastPunctuation(currentText); chars > 0 {
			textIndex++
			h.tts_last_text_index = textIndex
			h.SpeakAndPlay(segment, textIndex, round)
			processedChars += chars
		}
	}

	// Process remaining text
	remainingText := utils.JoinStrings(responseMessage)[processedChars:]
	if remainingText != "" {
		textIndex++
		h.tts_last_text_index = textIndex
		h.SpeakAndPlay(remainingText, textIndex, round)
	}

	// Get complete response content
	content := utils.JoinStrings(responseMessage)

	// Add VLLLM response to dialogue history
	h.dialogueManager.Put(chat.Message{
		Role:    "assistant",
		Content: content,
	})

	// Save assistant message to conversation (text only, no audio)
	if h.config.SaveConversationWithAudio {
		h.saveAssistantMessageToConversation(content)
	}

	h.LogInfo(fmt.Sprintf("VLLLM response processing completed %v", map[string]interface{}{
		"content_length": len(content),
		"text_segments":  textIndex,
	}))

	return nil
}

// saveUserAudioForConversation saves user audio buffer to file for conversation saving
// Returns the audio file path if successful, empty string otherwise
func (h *ConnectionHandler) saveUserAudioForConversation() string {
	if !h.config.SaveConversationWithAudio || len(h.currentUserAudioBuffer) == 0 {
		return ""
	}

	// Create conversation directory
	conversationDir := filepath.Join(h.config.ConversationAudioDir, h.conversationID)
	if err := os.MkdirAll(conversationDir, 0755); err != nil {
		h.LogError(fmt.Sprintf("Failed to create conversation directory: %v", err))
		return ""
	}

	// Generate filename for user audio
	filename := fmt.Sprintf("user_round_%d_%d.wav", h.userAudioRound, len(h.conversationAudioFiles)+1)
	targetPath := filepath.Join(conversationDir, filename)

	// Save audio buffer to WAV file
	_, err := utils.SaveAudioToWavFile(
		h.currentUserAudioBuffer,
		targetPath,
		h.clientAudioSampleRate,
		h.clientAudioChannels,
		16, // bits per sample
		false,
	)
	if err != nil {
		h.LogError(fmt.Sprintf("Failed to save user audio file: %v", err))
		return ""
	}

	h.conversationAudioFiles = append(h.conversationAudioFiles, targetPath)
	h.LogDebug(fmt.Sprintf("Saved user audio file: %s (size: %d bytes)", targetPath, len(h.currentUserAudioBuffer)))

	// Clear buffer for next round
	h.currentUserAudioBuffer = make([]byte, 0)

	return targetPath
}

// saveUserMessageToConversation saves user message with audio path to database immediately
func (h *ConnectionHandler) saveUserMessageToConversation(text string, audioPath string) {
	if h.agentID == 0 || h.conversationID == "" {
		h.LogError(fmt.Sprintf("[Conversation] Cannot save: agentID=%d, conversationID=%s", h.agentID, h.conversationID))
		return
	}

	h.LogInfo(fmt.Sprintf("[Conversation] Saving user message to DB: agentID=%d, userID=%d, conversationID=%s, text=%s", h.agentID, h.userID, h.conversationID, text))

	// Get current conversation or create new one
	tx := database.GetDB()
	existingDialog, err := database.GetAgentDialogByConversationIDAndUser(tx, h.agentID, h.userID, h.conversationID)

	var conversationData map[string]interface{}
	var messages []map[string]interface{}

	if err == nil && existingDialog != nil {
		// Parse existing conversation
		if err := json.Unmarshal([]byte(existingDialog.Dialog), &conversationData); err != nil {
			// If parsing fails, create new structure
			conversationData = make(map[string]interface{})
			messages = []map[string]interface{}{}
		} else {
			// Extract messages from existing dialog
			if dialog, ok := conversationData["dialog"].([]interface{}); ok {
				messages = make([]map[string]interface{}, 0, len(dialog))
				for _, msg := range dialog {
					if msgMap, ok := msg.(map[string]interface{}); ok {
						messages = append(messages, msgMap)
					}
				}
			} else {
				messages = []map[string]interface{}{}
			}
		}
	} else {
		// Create new conversation structure
		conversationData = make(map[string]interface{})
		messages = []map[string]interface{}{}
		// Update agent's conversation ID
		if err := database.SaveAgentConversation(tx, h.agentID, h.conversationID); err != nil {
			h.LogError(fmt.Sprintf("Failed to update agent conversation ID: %v", err))
		}
	}

	// Add user message with audio path
	userMsg := map[string]interface{}{
		"role":    "user",
		"content": text,
	}
	if audioPath != "" {
		userMsg["audio_file"] = audioPath
	}
	messages = append(messages, userMsg)

	// Update conversation data
	conversationData["dialog"] = messages

	// Save to database
	fullJSON, err := json.Marshal(conversationData)
	if err != nil {
		h.LogError(fmt.Sprintf("Failed to marshal conversation data: %v", err))
		return
	}

	if err := database.SaveAgentDialog(tx, h.agentID, h.userID, string(fullJSON), h.conversationID); err != nil {
		h.LogError(fmt.Sprintf("[Conversation] Failed to save user message to database: %v", err))
		return
	}

	h.LogInfo(fmt.Sprintf("[Conversation] Successfully saved user message to database: text=%s, audio=%s", text, audioPath))
}

// saveAssistantMessageToConversation saves assistant message (text only) to database immediately
func (h *ConnectionHandler) saveAssistantMessageToConversation(text string) {
	if h.agentID == 0 || h.conversationID == "" || !h.config.SaveConversationWithAudio {
		if h.agentID == 0 {
			h.LogDebug("[Conversation] Cannot save assistant message: agentID is 0")
		}
		if h.conversationID == "" {
			h.LogDebug("[Conversation] Cannot save assistant message: conversationID is empty")
		}
		return
	}

	h.LogInfo(fmt.Sprintf("[Conversation] Saving assistant message to DB: agentID=%d, userID=%d, conversationID=%s", h.agentID, h.userID, h.conversationID))

	// Get current conversation
	tx := database.GetDB()
	existingDialog, err := database.GetAgentDialogByConversationIDAndUser(tx, h.agentID, h.userID, h.conversationID)

	var conversationData map[string]interface{}
	var messages []map[string]interface{}

	if err == nil && existingDialog != nil {
		// Parse existing conversation
		if err := json.Unmarshal([]byte(existingDialog.Dialog), &conversationData); err != nil {
			conversationData = make(map[string]interface{})
			messages = []map[string]interface{}{}
		} else {
			// Extract messages from existing dialog
			if dialog, ok := conversationData["dialog"].([]interface{}); ok {
				messages = make([]map[string]interface{}, 0, len(dialog))
				for _, msg := range dialog {
					if msgMap, ok := msg.(map[string]interface{}); ok {
						messages = append(messages, msgMap)
					}
				}
			} else {
				messages = []map[string]interface{}{}
			}
		}
	} else {
		// No existing conversation, skip saving assistant message without user message
		return
	}

	// Add assistant message (text only, no audio)
	assistantMsg := map[string]interface{}{
		"role":    "assistant",
		"content": text,
	}
	messages = append(messages, assistantMsg)

	// Update conversation data
	conversationData["dialog"] = messages

	// Save to database
	fullJSON, err := json.Marshal(conversationData)
	if err != nil {
		h.LogError(fmt.Sprintf("Failed to marshal conversation data: %v", err))
		return
	}

	if err := database.SaveAgentDialog(tx, h.agentID, h.userID, string(fullJSON), h.conversationID); err != nil {
		h.LogError(fmt.Sprintf("[Conversation] Failed to save assistant message to database: %v", err))
		return
	}

	h.LogInfo(fmt.Sprintf("[Conversation] Successfully saved assistant message to database: text=%s", text))
}
