package handlers

import (
	"context"
	"fmt"
	"log"

	"xiaozhi-mcp-server/pkg/weather"

	"github.com/mark3labs/mcp-go/mcp"
)

// WeatherHandler handles weather requests
type WeatherHandler struct{}

// NewWeatherHandler creates a new weather handler
func NewWeatherHandler() *WeatherHandler {
	return &WeatherHandler{}
}

// Name returns the tool name
func (h *WeatherHandler) Name() string {
	return "check_weather"
}

// Description returns the tool description
func (h *WeatherHandler) Description() string {
	return "Get current weather information for a specified location"
}

// InputSchema returns the JSON schema for tool parameters
func (h *WeatherHandler) InputSchema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"location": map[string]interface{}{
				"type":        "string",
				"description": "City name or location (e.g., 'Ho Chi Minh City', 'Hanoi')",
			},
			"units": map[string]interface{}{
				"type":        "string",
				"description": "Temperature units - 'celsius' or 'fahrenheit' (default: 'celsius')",
				"enum":        []string{"celsius", "fahrenheit"},
			},
		},
		Required: []string{"location"},
	}
}

// Handle executes the weather check tool
func (h *WeatherHandler) Handle(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Printf("[Handler] 🌤️  WeatherHandler: Starting to check weather")

	// Extract credentials from args (passed by main server from database)
	credentials, _ := args["_credentials"].(map[string]interface{})

	// Remove credentials from args to avoid exposing them in logs
	delete(args, "_credentials")

	location, _ := args["location"].(string)
	if location == "" {
		log.Printf("[Handler] ❌ WeatherHandler: Missing required parameter: location")
		return mcp.NewToolResultError("Missing required parameter: location"), nil
	}

	units := "celsius"
	if unitsVal, ok := args["units"].(string); ok && unitsVal != "" {
		units = unitsVal
	}
	log.Printf("[Handler] 🌤️  WeatherHandler: Requested location: %s, units: %s", location, units)

	if credentials == nil {
		log.Printf("[Handler] ⚠️  WeatherHandler: Weather credentials not configured")
		message := fmt.Sprintf(
			"Weather service is not yet configured. Please configure weather API credentials (e.g., OpenWeatherMap API key) in the service credentials page. (Requested location: %s, units: %s)",
			location,
			units,
		)
		return mcp.NewToolResultText(message), nil
	}

	log.Printf("[Handler] 🌤️  WeatherHandler: Creating weather client")
	// Create weather client
	weatherClient, err := weather.NewClient(credentials)
	if err != nil {
		log.Printf("[Handler] ❌ WeatherHandler: Failed to create weather client: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create weather client: %v", err)), nil
	}

	log.Printf("[Handler] 🌤️  WeatherHandler: Fetching weather data for %s", location)
	// Get weather
	weatherData, err := weatherClient.GetWeather(location, units)
	if err != nil {
		log.Printf("[Handler] ❌ WeatherHandler: Failed to get weather: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get weather: %v", err)), nil
	}

	log.Printf("[Handler] 🌤️  WeatherHandler: Received weather data - Temp: %.1f, Condition: %s, Humidity: %d%%",
		weatherData.Temperature, weatherData.Description, weatherData.Humidity)

	// Format response
	tempUnit := "°C"
	if units == "fahrenheit" {
		tempUnit = "°F"
	}
	message := fmt.Sprintf(
		"Weather in %s:\nTemperature: %.1f%s (feels like %.1f%s)\nCondition: %s\nHumidity: %d%%\nWind Speed: %.1f m/s",
		weatherData.Location,
		weatherData.Temperature, tempUnit,
		weatherData.FeelsLike, tempUnit,
		weatherData.Description,
		weatherData.Humidity,
		weatherData.WindSpeed,
	)

	log.Printf("[Handler] ✅ WeatherHandler: Successfully formatted weather response")
	return mcp.NewToolResultText(message), nil
}
