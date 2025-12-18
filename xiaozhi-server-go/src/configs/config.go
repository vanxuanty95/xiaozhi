package configs

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config main configuration structure
type Config struct {
	Server struct {
		IP    string `yaml:"ip" json:"ip"`
		Port  int    `yaml:"port" json:"port"`
		Token string `json:"token"`
		Auth  struct {
			Store struct {
				Type   string `yaml:"type" json:"type"`     // memory/file/redis
				Expiry int    `yaml:"expiry" json:"expiry"` // Expiry time (hours)
			} `yaml:"store" json:"store"`
		} `yaml:"auth" json:"auth"`
		ServerVersion string `yaml:"server_version" json:"server_version"`
	} `yaml:"server" json:"server"`

	// Transport layer configuration
	Transport struct {
		WebSocket struct {
			Enabled bool   `yaml:"enabled" json:"enabled"`
			IP      string `yaml:"ip" json:"ip"`
			Port    int    `yaml:"port" json:"port"`
		} `yaml:"websocket" json:"websocket"`

		MQTTUDP struct {
			Enabled bool `yaml:"enabled" json:"enabled"`
			MQTT    struct {
				IP   string `yaml:"ip" json:"ip"`
				Port int    `yaml:"port" json:"port"`
				QoS  int    `yaml:"qos" json:"qos"`
			} `yaml:"mqtt" json:"mqtt"`
			UDP struct {
				IP                string `yaml:"ip" json:"ip"`
				ShowPort          int    `yaml:"show_port" json:"show_port"` // Display port
				Port              int    `yaml:"port" json:"port"`
				SessionTimeout    string `yaml:"session_timeout" json:"session_timeout"`
				MaxPacketSize     int    `yaml:"max_packet_size" json:"max_packet_size"`
				EnableReliability bool   `yaml:"enable_reliability" json:"enable_reliability"`
			} `yaml:"udp" json:"udp"`
		} `yaml:"mqtt_udp" json:"mqtt_udp"`
	} `yaml:"transport" json:"transport"`

	Log struct {
		LogLevel string `yaml:"log_level" json:"log_level"`
		LogDir   string `yaml:"log_dir" json:"log_dir"`
		LogFile  string `yaml:"log_file" json:"log_file"`
	} `yaml:"log" json:"log"`

	Web struct {
		Port         int    `yaml:"port" json:"port"`
		StaticDir    string `yaml:"static_dir" json:"static_dir"`
		Websocket    string `yaml:"websocket" json:"websocket"`
		VisionURL    string `yaml:"vision" json:"vision"`
		ActivateText string `yaml:"activate_text" json:"activate_text"` // Text to carry when sending activation code
	} `yaml:"web" json:"web"`

	DefaultPrompt             string        `yaml:"prompt"             json:"prompt"`
	Roles                     []Role        `yaml:"roles"              json:"roles"` // Role list
	DeleteAudio               bool          `yaml:"delete_audio"       json:"delete_audio"`
	QuickReply                bool          `yaml:"quick_reply"        json:"quick_reply"`
	QuickReplyWords           []string      `yaml:"quick_reply_words"  json:"quick_reply_words"`
	LocalMCPFun               []LocalMCPFun `yaml:"local_mcp_fun"      json:"local_mcp_fun"`                          // Local MCP function mapping
	SaveTTSAudio              bool          `yaml:"save_tts_audio"  json:"save_tts_audio"`                            // Whether to save TTS audio files
	SaveUserAudio             bool          `yaml:"save_user_audio" json:"save_user_audio"`                           // Whether to save user audio files
	SaveConversationWithAudio bool          `yaml:"save_conversation_with_audio" json:"save_conversation_with_audio"` // Whether to save conversation with audio files for debugging
	ConversationAudioDir      string        `yaml:"conversation_audio_dir" json:"conversation_audio_dir"`             // Directory to save conversation audio files

	SelectedModule map[string]string `yaml:"selected_module" json:"selected_module"`

	PoolConfig    PoolConfig    `yaml:"pool_config"`
	McpPoolConfig McpPoolConfig `yaml:"mcp_pool_config"`

	ASR   map[string]ASRConfig  `yaml:"ASR"   json:"ASR"`
	TTS   map[string]TTSConfig  `yaml:"TTS"   json:"TTS"`
	LLM   map[string]LLMConfig  `yaml:"LLM"   json:"LLM"`
	VLLLM map[string]VLLMConfig `yaml:"VLLLM" json:"VLLLM"`

	CMDExit []string `yaml:"CMD_exit" json:"CMD_exit"`
}

type LocalMCPFun struct {
	Name        string `yaml:"name"         json:"name"`        // Function name
	Description string `yaml:"description"  json:"description"` // Function description
	Enabled     bool   `yaml:"enabled"      json:"enabled"`     // Whether enabled
}

type Role struct {
	Name        string `yaml:"name"         json:"name"`        // Role name
	Description string `yaml:"description"  json:"description"` // Role description
	Enabled     bool   `yaml:"enabled"      json:"enabled"`     // Whether enabled
}

type PoolConfig struct {
	PoolMinSize       int `yaml:"pool_min_size"`
	PoolMaxSize       int `yaml:"pool_max_size"`
	PoolRefillSize    int `yaml:"pool_refill_size"`
	PoolCheckInterval int `yaml:"pool_check_interval"`
}
type McpPoolConfig struct {
	PoolMinSize       int `yaml:"pool_min_size"`
	PoolMaxSize       int `yaml:"pool_max_size"`
	PoolRefillSize    int `yaml:"pool_refill_size"`
	PoolCheckInterval int `yaml:"pool_check_interval"`
}

// ASRConfig ASR configuration structure
type ASRConfig map[string]interface{}

type VoiceInfo struct {
	Name        string `yaml:"name"         json:"name"`         // Voice name, corresponds to TTS tone string, e.g., zh_female_wanwanxiaohe_moon_bigtts
	Language    string `yaml:"language"     json:"language"`     // Language, marks language for frontend selection
	DisplayName string `yaml:"display_name" json:"display_name"` // Display name, for frontend display, e.g., Wanwan Xiaohe
	Sex         string `yaml:"sex"          json:"sex"`          // Gender, male/female
	Description string `yaml:"description"  json:"description"`  // Voice description
	AudioURL    string `yaml:"audio_url"    json:"audio_url"`    // Audio URL for preview
}

// TTSConfig TTS configuration structure
type TTSConfig struct {
	Type            string      `yaml:"type"             json:"type"`             // TTS type
	Voice           string      `yaml:"voice"            json:"voice"`            // Voice name
	Rate            string      `yaml:"rate"             json:"rate"`             // Speech rate (provider-specific). For Edge: "+20%" / "-10%"
	Format          string      `yaml:"format"           json:"format"`           // Output format
	OutputDir       string      `yaml:"output_dir"       json:"output_dir"`       // Output directory
	AppID           string      `yaml:"appid"            json:"appid"`            // Application ID
	Token           string      `yaml:"token"            json:"token"`            // API key
	Cluster         string      `yaml:"cluster"          json:"cluster"`          // Cluster info
	SupportedVoices []VoiceInfo `yaml:"supported_voices" json:"supported_voices"` // Supported voice list
}

// LLMConfig LLM configuration structure
type LLMConfig struct {
	Type        string                 `yaml:"type"        json:"type"`        // LLM type
	ModelName   string                 `yaml:"model_name"  json:"model_name"`  // Model name
	BaseURL     string                 `yaml:"url"         json:"url"`         // API address
	APIKey      string                 `yaml:"api_key"     json:"api_key"`     // API key
	Temperature float64                `yaml:"temperature" json:"temperature"` // Temperature parameter
	MaxTokens   int                    `yaml:"max_tokens"  json:"max_tokens"`  // Maximum tokens
	TopP        float64                `yaml:"top_p"       json:"top_p"`       // TopP parameter
	Extra       map[string]interface{} `yaml:",inline"     json:"extra"`       // Extra configuration
}

// SecurityConfig image security configuration structure
type SecurityConfig struct {
	MaxFileSize       int64    `yaml:"max_file_size"      json:"max_file_size"`      // Maximum file size (bytes)
	MaxPixels         int64    `yaml:"max_pixels"         json:"max_pixels"`         // Maximum pixel count
	MaxWidth          int      `yaml:"max_width"          json:"max_width"`          // Maximum width
	MaxHeight         int      `yaml:"max_height"         json:"max_height"`         // Maximum height
	AllowedFormats    []string `yaml:"allowed_formats"    json:"allowed_formats"`    // Allowed image formats
	EnableDeepScan    bool     `yaml:"enable_deep_scan"   json:"enable_deep_scan"`   // Enable deep security scan
	ValidationTimeout string   `yaml:"validation_timeout" json:"validation_timeout"` // Validation timeout
}

// VLLMConfig VLLLM configuration structure (vision language model)
type VLLMConfig struct {
	Type        string                 `yaml:"type"        json:"type"`        // API type, reuses LLM type
	ModelName   string                 `yaml:"model_name"  json:"model_name"`  // Model name, uses vision-supported model
	BaseURL     string                 `yaml:"url"         json:"url"`         // API address
	APIKey      string                 `yaml:"api_key"     json:"api_key"`     // API key
	Temperature float64                `yaml:"temperature" json:"temperature"` // Temperature parameter
	MaxTokens   int                    `yaml:"max_tokens"  json:"max_tokens"`  // Maximum tokens
	TopP        float64                `yaml:"top_p"       json:"top_p"`       // TopP parameter
	Security    SecurityConfig         `yaml:"security"    json:"security"`    // Image security configuration
	Extra       map[string]interface{} `yaml:",inline"     json:"extra"`       // Extra configuration
}

var (
	Cfg *Config
)

func (cfg *Config) ToString() string {
	data, _ := yaml.Marshal(cfg)
	return string(data)
}

func (cfg *Config) FromString(data string) error {
	return yaml.Unmarshal([]byte(data), cfg)
}

func (cfg *Config) SaveToDB(dbi ConfigDBInterface) error {
	data := cfg.ToString()
	return dbi.UpdateServerConfig(data)
}

// LoadConfig loads configuration
// Fully load configuration from database, if database is empty use default configuration and initialize database
func LoadConfig(dbi ConfigDBInterface) (*Config, string, error) {
	bUseDatabaseCfg := true
	// Try to load configuration from database
	cfgStr, err := dbi.LoadServerConfig()
	if err != nil {
		fmt.Println("Failed to load server configuration:", err)
		return nil, "", err
	}

	config := &Config{}

	path := "database:serverConfig"
	if cfgStr != "" {
		config.FromString(cfgStr)
		// Providers are loaded from provider tables (MySQL/SQLite) only.
		// Any provider sections inside cfg_str are ignored.
		config.ASR = make(map[string]ASRConfig)
		config.TTS = make(map[string]TTSConfig)
		config.LLM = make(map[string]LLMConfig)
		config.VLLLM = make(map[string]VLLMConfig)
		LoadProvidersFromDB(dbi, config)
		config = CheckAndModifyConfig(config)
		Cfg = config
		if bUseDatabaseCfg {
			return Cfg, path, nil
		}
	}

	// Try to read from file
	path = ".config.yaml"
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Println("Failed to find config file:", err)
		path = "config.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		// Failed to read config file, use default configuration
		config = NewDefaultInitConfig()
		data, _ = yaml.Marshal(config)
	} else {
		if err := yaml.Unmarshal(data, config); err != nil {
			return nil, path, err
		}
	}

	err = dbi.InitServerConfig(string(data))
	if err != nil {
		fmt.Println("Failed to initialize server configuration to database:", err)
	}
	config = CheckAndModifyConfig(config)
	Cfg = config
	return config, path, nil
}

func LoadProvidersFromDB(dbi ConfigDBInterface, cfg *Config) {
	// Load ASR provider configuration
	asrData := dbi.LoadProviderData("ASR", 0)
	if asrData != nil {
		//fmt.Println("ASR Providers:", asrData)
		cfg.ASR = make(map[string]ASRConfig)
		for name, dataStr := range asrData {
			var asrConfig ASRConfig
			if err := yaml.Unmarshal([]byte(dataStr), &asrConfig); err == nil {
				cfg.ASR[name] = asrConfig
			}
		}
	}
	// Load TTS provider configuration
	ttsData := dbi.LoadProviderData("TTS", 0)
	if ttsData != nil {
		//fmt.Println("TTS Providers:", ttsData)
		if cfg.TTS == nil {
			cfg.TTS = make(map[string]TTSConfig)
		}
		for name, dataStr := range ttsData {
			var ttsConfig TTSConfig
			if err := yaml.Unmarshal([]byte(dataStr), &ttsConfig); err == nil {
				cfg.TTS[name] = ttsConfig
			}
		}
	}
	// Load LLM provider configuration
	llmData := dbi.LoadProviderData("LLM", 0)
	if llmData != nil {
		//fmt.Println("LLM Providers:", llmData)
		cfg.LLM = make(map[string]LLMConfig)
		for name, dataStr := range llmData {
			var llmConfig LLMConfig
			if err := yaml.Unmarshal([]byte(dataStr), &llmConfig); err == nil {
				cfg.LLM[name] = llmConfig
			}
		}
	}
	// Load VLLLM provider configuration
	vllmData := dbi.LoadProviderData("VLLLM", 0)
	if vllmData != nil {
		//fmt.Println("VLLLM Providers:", vllmData)
		cfg.VLLLM = make(map[string]VLLMConfig)
		for name, dataStr := range vllmData {
			var vllmConfig VLLMConfig
			if err := yaml.Unmarshal([]byte(dataStr), &vllmConfig); err == nil {
				cfg.VLLLM[name] = vllmConfig
			}
		}
	}
}

func CheckAndModifyConfig(cfg *Config) *Config {
	// Check Cfg.LocalMCPFun to be all lowercase and remove spaces
	if cfg.LocalMCPFun == nil {
		cfg.LocalMCPFun = []LocalMCPFun{}
	}
	fmt.Printf("Check config: LocalMCPFun cnt %d\n", len(cfg.LocalMCPFun))
	if len(cfg.LocalMCPFun) < 10 {
		for i := 0; i < len(cfg.LocalMCPFun); i++ {
			cfg.LocalMCPFun[i].Name = strings.ToLower(strings.TrimSpace(cfg.LocalMCPFun[i].Name))
			cfg.LocalMCPFun[i].Description = strings.ToLower(strings.TrimSpace(cfg.LocalMCPFun[i].Description))
		}
	}
	// Check if default configured ASR, LLM, TTS and VLLLM exist
	if cfg.SelectedModule == nil {
		cfg.SelectedModule = map[string]string{}
	}
	if cfg.LLM == nil {
		cfg.LLM = map[string]LLMConfig{}
	}
	if cfg.VLLLM == nil {
		cfg.VLLLM = map[string]VLLMConfig{}
	}
	if cfg.ASR == nil {
		cfg.ASR = map[string]ASRConfig{}
	}
	if cfg.TTS == nil {
		cfg.TTS = map[string]TTSConfig{}
	}
	fmt.Printf("Check config: LLM:%d, VLLLM:%d, ASR:%d, TTS:%d\n", len(cfg.LLM), len(cfg.VLLLM), len(cfg.ASR), len(cfg.TTS))
	fmt.Println("Check config: SelectedModule", cfg.SelectedModule)
	// If SelectedModule is not selected or the selected one doesn't exist, select the first one
	llmName, ok := cfg.SelectedModule["LLM"]
	_, exists := cfg.LLM[llmName]
	if !ok || llmName == "" || !exists {
		// Select an available LLM as default
		for name := range cfg.LLM {
			cfg.SelectedModule["LLM"] = name
			fmt.Println("Default LLM not set or selected LLM doesn't exist, set to", name)
			break
		}
	}
	defaulCfg := NewDefaultInitConfig()
	if len(cfg.LLM) == 0 {
		fmt.Println("Warning: No available LLM provider, using default configuration!")
		cfg.LLM = defaulCfg.LLM
		for name := range cfg.LLM {
			cfg.SelectedModule["LLM"] = name
			fmt.Println("Default LLM set to", name)
			break
		}
	}

	vlllmName, ok := cfg.SelectedModule["VLLLM"]
	_, exists = cfg.VLLLM[vlllmName]
	if !ok || vlllmName == "" || !exists {
		// Select an available VLLLM as default
		for name := range cfg.VLLLM {
			cfg.SelectedModule["VLLLM"] = name
			fmt.Println("Default VLLLM not set or selected VLLLM doesn't exist, set to", name)
			break
		}
	}
	if len(cfg.VLLLM) == 0 {
		fmt.Println("Warning: No available VLLLM provider, using default configuration!")
		cfg.VLLLM = defaulCfg.VLLLM
		for name := range cfg.VLLLM {
			cfg.SelectedModule["VLLLM"] = name
			fmt.Println("Default VLLLM set to", name)
			break
		}
	}

	asrName, ok := cfg.SelectedModule["ASR"]
	_, exists = cfg.ASR[asrName]
	// ASRConfig is map[string]interface{}, only check if key exists and name is not empty
	if !ok || asrName == "" || !exists {
		// Select an available ASR as default
		for name := range cfg.ASR {
			cfg.SelectedModule["ASR"] = name
			fmt.Println("Default ASR not set or selected ASR doesn't exist, set to", name)
			break
		}
	}

	if len(cfg.ASR) == 0 {
		fmt.Println("Warning: No available ASR provider, using default configuration!")
		cfg.ASR = defaulCfg.ASR
		for name := range cfg.ASR {
			cfg.SelectedModule["ASR"] = name
			fmt.Println("Default ASR set to", name)
			break
		}
	}

	ttsName, ok := cfg.SelectedModule["TTS"]
	_, exists = cfg.TTS[ttsName]
	if !ok || ttsName == "" || !exists {
		// Select an available TTS as default
		for name := range cfg.TTS {
			cfg.SelectedModule["TTS"] = name
			fmt.Println("Default TTS not set or selected TTS doesn't exist, set to", name)
			break
		}
	}

	if len(cfg.TTS) == 0 {
		fmt.Println("Warning: No available TTS provider, using default configuration!")
		cfg.TTS = defaulCfg.TTS
		for name := range cfg.TTS {
			cfg.SelectedModule["TTS"] = name
			fmt.Println("Default TTS set to", name)
			break
		}
	}

	return cfg
}
