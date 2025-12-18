package weather

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client handles weather API operations (OpenWeatherMap)
type Client struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewClient creates a new weather client from credentials map
func NewClient(credentials map[string]interface{}) (*Client, error) {
	c := &Client{
		baseURL: "https://api.openweathermap.org/data/2.5/weather",
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	// Extract API key
	if val, ok := credentials["api_key"].(string); ok {
		c.apiKey = val
	} else if val, ok := credentials["weather_api_key"].(string); ok {
		c.apiKey = val
	} else {
		return nil, fmt.Errorf("weather API key not found in credentials")
	}

	return c, nil
}

// WeatherData represents weather information
type WeatherData struct {
	Location    string  `json:"location"`
	Temperature float64 `json:"temperature"`
	FeelsLike   float64 `json:"feels_like"`
	Description string  `json:"description"`
	Humidity    int     `json:"humidity"`
	WindSpeed   float64 `json:"wind_speed"`
	Units       string  `json:"units"`
}

// OpenWeatherMapResponse represents the API response
type OpenWeatherMapResponse struct {
	Name string `json:"name"`
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		Humidity  int     `json:"humidity"`
	} `json:"main"`
	Weather []struct {
		Description string `json:"description"`
	} `json:"weather"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
}

// GetWeather fetches weather information for a location
func (c *Client) GetWeather(location string, units string) (*WeatherData, error) {
	// Build URL
	params := url.Values{}
	params.Set("q", location)
	params.Set("appid", c.apiKey)

	// Set units (metric for celsius, imperial for fahrenheit)
	if units == "fahrenheit" {
		params.Set("units", "imperial")
	} else {
		params.Set("units", "metric")
	}

	reqURL := fmt.Sprintf("%s?%s", c.baseURL, params.Encode())

	// Make request
	resp, err := c.client.Get(reqURL)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("weather API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var apiResp OpenWeatherMapResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert to our format
	weatherData := &WeatherData{
		Location:    apiResp.Name,
		Temperature: apiResp.Main.Temp,
		FeelsLike:   apiResp.Main.FeelsLike,
		Humidity:    apiResp.Main.Humidity,
		WindSpeed:   apiResp.Wind.Speed,
		Units:       units,
	}

	if len(apiResp.Weather) > 0 {
		weatherData.Description = apiResp.Weather[0].Description
	}

	return weatherData, nil
}
