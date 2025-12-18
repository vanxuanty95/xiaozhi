package homeassistant

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client handles Home Assistant API operations
type Client struct {
	apiURL string
	token  string
	client *http.Client
}

// NewClient creates a new Home Assistant client from credentials map
func NewClient(credentials map[string]interface{}) (*Client, error) {
	c := &Client{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	// Extract URL
	if val, ok := credentials["url"].(string); ok {
		c.apiURL = val
	} else if val, ok := credentials["home_assistant_url"].(string); ok {
		c.apiURL = val
	} else {
		return nil, fmt.Errorf("Home Assistant URL not found in credentials")
	}

	// Remove trailing slash
	if len(c.apiURL) > 0 && c.apiURL[len(c.apiURL)-1] == '/' {
		c.apiURL = c.apiURL[:len(c.apiURL)-1]
	}

	// Extract token
	if val, ok := credentials["token"].(string); ok {
		c.token = val
	} else if val, ok := credentials["home_assistant_token"].(string); ok {
		c.token = val
	} else {
		return nil, fmt.Errorf("Home Assistant token not found in credentials")
	}

	return c, nil
}

// ServiceCallRequest represents a Home Assistant service call
type ServiceCallRequest struct {
	EntityID    string                 `json:"entity_id"`
	Service     string                 `json:"service"`
	ServiceData map[string]interface{} `json:"service_data,omitempty"`
}

// CallService calls a Home Assistant service
func (c *Client) CallService(entityID, service string, serviceData map[string]interface{}) (map[string]interface{}, error) {
	// Parse entity_id to get domain (e.g., "light.living_room" -> domain: "light")
	parts := splitEntityID(entityID)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid entity_id format: %s (expected format: domain.entity)", entityID)
	}
	domain := parts[0]

	// Build API URL
	url := fmt.Sprintf("%s/api/services/%s/%s", c.apiURL, domain, service)

	// Build request body
	reqBody := map[string]interface{}{
		"entity_id": entityID,
	}
	if serviceData != nil && len(serviceData) > 0 {
		for k, v := range serviceData {
			reqBody[k] = v
		}
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	req.Header.Set("Content-Type", "application/json")

	// Make request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Home Assistant API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var result []map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		// Try as single object
		var singleResult map[string]interface{}
		if err2 := json.Unmarshal(body, &singleResult); err2 != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}
		return singleResult, nil
	}

	if len(result) > 0 {
		return result[0], nil
	}

	return map[string]interface{}{"status": "success"}, nil
}

// splitEntityID splits entity_id into domain and entity parts
func splitEntityID(entityID string) []string {
	for i, char := range entityID {
		if char == '.' {
			return []string{entityID[:i], entityID[i+1:]}
		}
	}
	return []string{entityID}
}
