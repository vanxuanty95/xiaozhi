package goldprice

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	sjcAPIURL = "https://sjc.com.vn/GoldPrice/Services/PriceService.ashx"
	timeout   = 10 * time.Second
)

// Client handles gold price API requests
type Client struct {
	httpClient *http.Client
}

// NewClient creates a new gold price client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// GoldPriceData represents a single gold price entry
type GoldPriceData struct {
	ID              int     `json:"Id"`
	TypeName        string  `json:"TypeName"`
	BranchName      string  `json:"BranchName"`
	Buy             string  `json:"Buy"`
	BuyValue        float64 `json:"BuyValue"`
	Sell            string  `json:"Sell"`
	SellValue       float64 `json:"SellValue"`
	BuyDiffer       *string `json:"BuyDiffer"`
	BuyDifferValue  float64 `json:"BuyDifferValue"`
	SellDiffer      *string `json:"SellDiffer"`
	SellDifferValue float64 `json:"SellDifferValue"`
	GroupDate       string  `json:"GroupDate"`
}

// GoldPriceResponse represents the API response
type GoldPriceResponse struct {
	Success    bool            `json:"success"`
	LatestDate string          `json:"latestDate"`
	Data       []GoldPriceData `json:"data"`
}

// GetGoldPrice fetches the current gold price from SJC API
func (c *Client) GetGoldPrice() (*GoldPriceResponse, error) {
	// Create POST request with required headers
	req, err := http.NewRequest("POST", sjcAPIURL, bytes.NewBuffer([]byte{}))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Make the request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse JSON response
	var goldPriceResp GoldPriceResponse
	if err := json.Unmarshal(body, &goldPriceResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if !goldPriceResp.Success {
		return nil, fmt.Errorf("API returned success=false")
	}

	return &goldPriceResp, nil
}
