package config

import (
	"os"
)

// Config holds the MCP server configuration
type Config struct {
	// Credentials for various services (read from environment)
	EmailIMAPServer string
	EmailIMAPPort   string
	EmailSMTPServer string
	EmailSMTPPort   string
	EmailUsername   string
	EmailPassword   string
	EmailUseSSL     string

	HomeAssistantURL   string
	HomeAssistantToken string

	WeatherAPIKey string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		WeatherAPIKey: os.Getenv("WEATHER_API_KEY"),
	}
}
