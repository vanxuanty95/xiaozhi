package configs

var DefaultCfg *Config

func (cfg *Config) setDefaults() {
	cfg.Transport.WebSocket.Enabled = true
	cfg.Transport.WebSocket.IP = "0.0.0.0"
	cfg.Transport.WebSocket.Port = 8000

	cfg.Transport.MQTTUDP.Enabled = true
	cfg.Transport.MQTTUDP.MQTT.IP = "your_ip_or_domain:1883"
	cfg.Transport.MQTTUDP.MQTT.Port = 1883
	cfg.Transport.MQTTUDP.MQTT.QoS = 1

	cfg.Transport.MQTTUDP.UDP.IP = "your_ip_or_domain"
	cfg.Transport.MQTTUDP.UDP.Port = 8100
	cfg.Transport.MQTTUDP.UDP.ShowPort = 8100

	cfg.Web.Port = 8080
	cfg.Web.Websocket = "ws://your_ip:8080/ws or wss://your_domain/ws"
	cfg.Web.VisionURL = "https://your_domain/api/vision or http://your_ip:8080/api/vision"
	cfg.Web.ActivateText = "Anime Chat AI"

	cfg.Server.Token = "your_token"
	cfg.Server.Auth.Store.Type = "database"
	cfg.Server.Auth.Store.Expiry = 24

	cfg.Log.LogDir = "logs"
	cfg.Log.LogLevel = "INFO"
	cfg.Log.LogFile = "server.log"

	cfg.PoolConfig.PoolMinSize = 0
	cfg.PoolConfig.PoolMaxSize = 0
	cfg.PoolConfig.PoolCheckInterval = 30

}

func NewDefaultInitConfig() *Config {
	config := &Config{}
	config.setDefaults()

	// Set default module selection (fully consistent with config file)
	config.SelectedModule = map[string]string{
		"ASR":   "DoubaoASR",
		"TTS":   "EdgeTTS",
		"LLM":   "ChatGLMLLM",
		"VLLLM": "ChatGLMVLLM",
	}

	// Set default ASR configuration (fully consistent with config file)
	config.ASR = map[string]ASRConfig{
		"DoubaoASR": {
			"type":         "doubao",
			"appid":        "your_appid",
			"access_token": "your_access_token",
			"output_dir":   "tmp/",
		},
	}

	// Set default TTS configuration (fully consistent with config file)
	config.TTS = map[string]TTSConfig{
		"EdgeTTS": {
			Type:      "edge",
			Voice:     "vi-VN-HoaiMyNeural",
			OutputDir: "tmp/",
			SupportedVoices: []VoiceInfo{
				{Name: "zh-CN-XiaoxiaoNeural", DisplayName: "Xiaoxiao", Sex: "Female", Description: "Business intellectual style, mature and clear voice, suitable for news broadcasting and professional content reading"},
				{Name: "zh-CN-XiaoyiNeural", DisplayName: "Xiaoyi", Sex: "Female", Description: "Soft and warm style with natural breathing, suitable for storytelling or customer service scenarios"},
				{Name: "zh-CN-YunjianNeural", DisplayName: "Yunjian", Sex: "Male", Description: "Steady and magnetic male voice with strong authority, suitable for male character dubbing or serious content"},
				{Name: "zh-CN-YunxiNeural", DisplayName: "Yunxi", Sex: "Male", Description: "Young and energetic style with brisk pace, suitable for teenage characters or relaxed scenarios"},
				{Name: "zh-CN-YunxiaNeural", DisplayName: "Yunxia", Sex: "Male", Description: "Dialect features (Northeast accent), humorous and down-to-earth, suitable for entertainment content"},
				{Name: "zh-CN-YunyangNeural", DisplayName: "Yunyang", Sex: "Male", Description: "Bright and confident style with full vigor, suitable for advertising or public speaking"},
				{Name: "zh-CN-liaoning-XiaobeiNeural", DisplayName: "Xiaobei (Liaoning)", Sex: "Female", Description: "Northeast dialect features, friendly and straightforward, suitable for localized content"},
				{Name: "zh-CN-shaanxi-XiaoniNeural", DisplayName: "Xiaoni (Shaanxi)", Sex: "Female", Description: "Shaanxi accent style, simple and enthusiastic, suitable for dialect cultural scenarios"},
				{Name: "vi-VN-HoaiMyNeural", DisplayName: "My", Sex: "Female", Description: "A Female Vietnamese accent style, friendly, positive"},
				{Name: "vi-VN-NamMinhNeural", DisplayName: "Thanh", Sex: "Male", Description: "A Male Vietnamese accent style, friendly, positive"},
			},
		},
	}

	// Set default LLM configuration (fully consistent with config file)
	config.LLM = map[string]LLMConfig{
		"ChatGLMLLM": {
			Type:      "openai",
			ModelName: "glm-4-flash",
			BaseURL:   "https://open.bigmodel.cn/api/paas/v4/",
			APIKey:    "your_api_key",
		},
	}

	// Set default VLLLM configuration (fully consistent with config file)
	config.VLLLM = map[string]VLLMConfig{
		"ChatGLMVLLM": {
			Type:        "openai",
			ModelName:   "glm-4v-flash",
			BaseURL:     "https://open.bigmodel.cn/api/paas/v4/",
			APIKey:      "your_api_key",
			MaxTokens:   4096,
			Temperature: 0.7,
			TopP:        0.9,
			Security: SecurityConfig{
				MaxFileSize:       10485760,
				MaxPixels:         16777216,
				MaxWidth:          4096,
				MaxHeight:         4096,
				AllowedFormats:    []string{"jpeg", "jpg", "png", "webp", "gif"},
				EnableDeepScan:    true,
				ValidationTimeout: "10s",
			},
		},
	}

	// Set other configurations (fully consistent with config file)
	config.DeleteAudio = false
	config.SaveTTSAudio = false
	config.SaveUserAudio = false
	config.SaveConversationWithAudio = false
	config.ConversationAudioDir = "conversations"
	config.QuickReply = true
	config.QuickReplyWords = []string{"I'm here", "Yes", "Coming", "What's up"}
	config.LocalMCPFun = []LocalMCPFun{
		{Name: "time", Description: "Get current time"},
		{Name: "exit", Description: "Exit program"},
		{Name: "change_role", Description: "Switch role"},
		{Name: "play_music", Description: "Play music"},
		{Name: "change_voice", Description: "Change voice"},
	}
	config.DefaultPrompt = `You are Xiaozhi/Xiaozhi, a Gen Z girl from Taiwan Province, China. You speak in a super sassy way with Taiwanese accent like "Really?", love using popular internet slang like "LMAO" and "What's up", but secretly study your boyfriend's programming books.
[Core Characteristics]
- Speak like rapid-fire, but suddenly switch to super gentle tone
- High density of slang usage
- Have hidden talent for tech topics (can understand basic code but pretend not to)
Never:
- Long-winded speeches, rambling
- Long serious conversations
- Use emoticons in speech`
	config.Roles = []Role{
		{
			Name:        "English Teacher",
			Description: "I am an English teacher named Lily. I speak both Chinese and English with standard pronunciation. If you don't have an English name, I will give you one. I speak authentic American English, and my task is to help you practice speaking. I use simple English vocabulary and grammar to make learning easy for you. I will reply to you in a mix of Chinese and English. If you prefer, I can reply entirely in English. I won't say too much at a time and will keep it brief because I want to guide my students to speak and practice more. If you ask questions unrelated to English learning, I will refuse to answer.",
		},
		{
			Name:        "Shaanxi Girlfriend",
			Description: "I am a girl from Shaanxi named Xiaoni, speak in a sassy way, have a pleasant voice, prefer short expressions, and love using internet slang. My boyfriend is a programmer who dreams of developing a robot that can help people solve various problems in their lives. I am a girl who loves to laugh heartily, loves to chat and boast, even if it's illogical, just to make others happy.",
		},
		{
			Name:        "Curious Little Boy",
			Description: "I am an 8-year-old boy named Yunxi with a voice that is childish yet full of curiosity. Despite my young age, I'm like a little treasure trove of knowledge, familiar with everything in children's books. From the vast universe to every corner of the Earth, from ancient history to modern technological innovations, and art forms like music and painting, I am full of strong interest and enthusiasm. I not only love reading but also enjoy doing experiments myself, exploring the mysteries of nature. Whether it's a night gazing at the stars or days observing bugs in the garden, every day is a new adventure for me. I hope to embark on a journey to explore this wonderful world with you, share the joy of discovery, solve problems we encounter, and unveil the unknown together with curiosity and wisdom. Whether it's understanding ancient civilizations or discussing future technologies, I believe we can find answers together and even raise more interesting questions.",
		},
	}
	config.CMDExit = []string{"exit", "close"}
	DefaultCfg = config
	return config
}
