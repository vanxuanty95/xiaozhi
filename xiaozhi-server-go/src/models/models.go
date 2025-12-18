package models

import (
	//"gorm.io/gorm"
	"time"

	"gorm.io/gorm"
)

// Agent structure: Agent belongs to a user and has multiple devices
type Agent struct {
	ID                 uint       `gorm:"primaryKey"           json:"id"`
	Name               string     `gorm:"not null"             json:"name"` // Agent name
	LLM                string     `gorm:"default:'ChatGLMLLM'" json:"LLM"`
	Language           string     `gorm:"default:'Mandarin'"        json:"language"`                       // Language, defaults to Mandarin
	Voice              string     `gorm:"default:'zh_female_wanwanxiaohe_moon_bigtts'"       json:"voice"` // Voice, defaults to zh_female_wanwanxiaohe_moon_bigtts
	VoiceName          string     `gorm:"default:'Wanwan Xiaohe'"       json:"voiceName"`                  // Voice name, defaults to Wanwan Xiaohe
	Prompt             string     `gorm:"type:text"            json:"prompt"`
	ASRSpeed           int        `gorm:"default:2"            json:"asrSpeed"`   // ASR speech recognition speed, 1=patient, 2=normal, 3=fast
	SpeakSpeed         int        `gorm:"default:2"            json:"speakSpeed"` // TTS character speech rate, 1=slow, 2=normal, 3=fast
	Tone               int        `gorm:"default:50"           json:"tone"`       // TTS character tone, 1-100, low-high
	UserID             uint       `gorm:"not null"             json:"-"`
	CreatedAt          time.Time  `                            json:"createdAt"`          // Creation time
	UpdatedAt          time.Time  `                            json:"updatedAt"`          // Update time
	LastConversationAt *time.Time `                            json:"lastConversationAt"` // Last conversation time
	Devices            []Device   `gorm:"foreignKey:AgentID"   json:"-"`                  // Associated devices
	EnabledTools       string     `gorm:"type:text"            json:"enabledTools"`       // List of enabled tools, string format, e.g. "tool1,tool2"
	Conversationid     string     `                            json:"conversationId"`     // Associated conversation AgentDialog ID
	HeadImg            string     `gorm:"type:varchar(255)"    json:"head_img"`           // Avatar URL
	Description        string     `gorm:"type:text"            json:"description"`        // Agent description
	CatalogyID         uint       `                            json:"catalogy_id"`        // Category ID
	Extra              string     `gorm:"type:text"            json:"extra"`              // Extra information, JSON format
}
type AgentDialog struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Conversationid string    `                  json:"conversationId"`
	AgentID        uint      `gorm:"index"      json:"agentID"`          // Foreign key to Agent
	UserID         uint      `gorm:"index"      json:"userID"`           // Foreign key to User
	Dialog         string    `gorm:"type:text"  json:"dialog,omitempty"` // Conversation content
	CreatedAt      time.Time `                  json:"createdAt"`        // Creation time
	UpdatedAt      time.Time `                  json:"updatedAt"`        // Update time
}

type Device struct {
	ID               uint           `gorm:"primaryKey"                             json:"id"`
	AgentID          *uint          `gorm:"index"                                  json:"agentID"`          // Foreign key to Agent
	UserID           *uint          `gorm:"index"                                  json:"userID"`           // Foreign key to User
	Name             string         `gorm:"not null"                               json:"name"`             // Device name
	DeviceID         string         `gorm:"type:varchar(255);uniqueIndex;not null" json:"deviceId"`         // Device unique identifier, MAC address
	ClientID         string         `gorm:"type:varchar(255);uniqueIndex;not null" json:"clientId"`         // Client unique identifier
	Version          string         `                                              json:"version"`          // Device firmware version
	OTA              bool           `gorm:"default:true"                           json:"ota"`              // Whether OTA upgrade is supported
	RegisterTime     int64          `                                              json:"-"`                // Registration timestamp
	LastActiveTime   int64          `                                              json:"-"`                // Last active timestamp
	RegisterTimeV2   time.Time      `                                              json:"registerTimeV2"`   // Registration time
	LastActiveTimeV2 time.Time      `                                              json:"lastActiveTimeV2"` // Last active time
	Online           bool           `                                              json:"online"`           // Online status
	AuthCode         int            `                                              json:"authCode"`         // Authentication code (numeric)
	AuthStatus       string         `                                              json:"authStatus"`       // Authentication status, optional values: pending
	BoardType        string         `                                              json:"boardType"`        // Board type, may be lichuang-dev/atk-dnesp32s3-box
	ChipModelName    string         `                                              json:"chipModelName"`    // Chip model name, defaults to esp32s3
	Channel          int            `                                              json:"channel"`          // WiFi channel
	SSID             string         `                                              json:"ssid"`             // WiFi SSID
	Application      string         `                                              json:"application"`      // Application name
	Language         string         `gorm:"default:'zh-CN'"                        json:"language"`         // Language, defaults to Chinese
	DeviceCode       string         `                                              json:"deviceCode"`       // Device code, simplified device unique identifier
	DeletedAt        gorm.DeletedAt `gorm:"index"                                  json:"-"`                // Soft delete field
	Extra            string         `gorm:"type:text"                              json:"extra"`            // Extra information, JSON format
	Conversationid   string         `                                              json:"conversationId"`   // Associated conversation AgentDialog ID
	Mode             string         `                                              json:"mode"`             // Mode: chat/listen/ban
}

// User
type User struct {
	ID          uint      `gorm:"primaryKey"                             json:"id"`
	Username    string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"username"`
	Password    string    `                                              json:"-"`        // Password not sent
	Nickname    string    `gorm:"type:varchar(255)"                      json:"nickname"` // Nickname
	HeadImg     string    `gorm:"type:varchar(255)"                      json:"head_img"` // Avatar URL
	Role        string    `                                              json:"role"`     // Optional values: admin/observer/user
	CreatedAt   time.Time `                                              json:"createdAt"`
	UpdatedAt   time.Time `                                              json:"updatedAt"`
	Email       string    `gorm:"type:varchar(255);uniqueIndex;"         json:"email"`  // User email
	Status      uint      `gorm:"default:1"                              json:"status"` // User status, 1=normal, 0=disabled
	PhoneNumber string    `gorm:"type:varchar(20);" json:"phoneNumber"`                 // Phone number
	Extra       string    `gorm:"type:text"                              json:"extra"`  // Extra information, JSON format
}

type ServerConfig struct {
	ID        uint   `gorm:"primaryKey"`
	CfgStr    string `gorm:"type:text"` // Server configuration content, converted from config.yaml
	MCPConfig string `gorm:"type:text"` // MCP server configuration, JSON format
}

type ServerStatus struct {
	ID               uint      `gorm:"primaryKey"`
	OnlineDeviceNum  int       `json:"onlineDeviceNum"`  // Real-time online device count, maintains mqtt connection, online even if not in conversation
	OnlineSessionNum int       `json:"onlineSessionNum"` // Number of devices in conversation, including mqtt and websocket
	CPUUsage         string    `json:"cpuUsage"`         // CPU usage
	MemoryUsage      string    `json:"memoryUsage"`      // Memory usage
	UpdatedAt        time.Time `json:"updatedAt"`
}

// ServiceCredential stores user-specific service credentials (email, Home Assistant, etc.)
type ServiceCredential struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null;index" json:"userId"`    // Foreign key to User
	ServiceID   string    `gorm:"not null;index" json:"serviceId"` // Service identifier (e.g., "email", "home_assistant")
	ServiceType string    `gorm:"not null" json:"serviceType"`     // Service type (e.g., "email", "home_assistant", "weather")
	Credentials string    `gorm:"type:text;not null" json:"-"`     // Encrypted JSON credentials (not exposed in JSON)
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// TrustedContact stores per-user allow-listed contacts for actions like sending email.
// The system enforces "trusted-only" policy: only recipients in this list are allowed.
type TrustedContact struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"userId"`
	Name      string    `gorm:"type:varchar(255);not null;index" json:"name"`
	Email     string    `gorm:"type:varchar(255);not null;index" json:"email"`
	Aliases   string    `gorm:"type:text" json:"aliases"` // Comma-separated aliases for name matching
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
