package handlers

import (
	"context"
	"fmt"
	"log"

	"xiaozhi-mcp-server/pkg/goldprice"

	"github.com/mark3labs/mcp-go/mcp"
)

// GoldPriceHandler handles gold price requests
type GoldPriceHandler struct {
	client *goldprice.Client
}

// NewGoldPriceHandler creates a new gold price handler
func NewGoldPriceHandler() *GoldPriceHandler {
	return &GoldPriceHandler{
		client: goldprice.NewClient(),
	}
}

// Name returns the tool name
func (h *GoldPriceHandler) Name() string {
	return "get_gold_price_vietnam"
}

// Description returns the tool description
func (h *GoldPriceHandler) Description() string {
	return "Get current gold price in Vietnam from SJC. Returns the buy and sell price for SJC gold in Ho Chi Minh City."
}

// InputSchema returns the JSON schema for tool parameters
func (h *GoldPriceHandler) InputSchema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type:       "object",
		Properties: map[string]interface{}{},
		Required:   []string{},
	}
}

// Handle executes the gold price tool
func (h *GoldPriceHandler) Handle(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Printf("[Handler] 💰 GoldPriceHandler: Starting to fetch gold price data")

	// Fetch gold price data
	log.Printf("[Handler] 💰 GoldPriceHandler: Calling GetGoldPrice API")
	resp, err := h.client.GetGoldPrice()
	if err != nil {
		log.Printf("[Handler] ❌ GoldPriceHandler: Failed to fetch gold price: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to fetch gold price: %v", err)), nil
	}

	log.Printf("[Handler] 💰 GoldPriceHandler: Received response with %d data items", len(resp.Data))

	// Check if we have data
	if len(resp.Data) == 0 {
		log.Printf("[Handler] ⚠️  GoldPriceHandler: No gold price data available in response")
		return mcp.NewToolResultError("No gold price data available"), nil
	}

	// Get the first item from the data array (as per requirements)
	firstItem := resp.Data[0]
	log.Printf("[Handler] 💰 GoldPriceHandler: Processing gold type: %s, Branch: %s, Date: %s",
		firstItem.TypeName, firstItem.BranchName, resp.LatestDate)

	// Format response according to requirements:
	// "The Buy Value price of SJC gold {{TypeName}} in {{BranchName}} on {{latestDate}} was {{BuyValue}}, Sell Value is {{SellValue}}"
	responseText := fmt.Sprintf(
		"The Buy Value price of SJC gold %s in %s on %s was %.0f, Sell Value is %.0f",
		firstItem.TypeName,
		firstItem.BranchName,
		resp.LatestDate,
		firstItem.BuyValue,
		firstItem.SellValue,
	)

	log.Printf("[Handler] ✅ GoldPriceHandler: Successfully formatted response (Buy: %.0f, Sell: %.0f)",
		firstItem.BuyValue, firstItem.SellValue)

	return mcp.NewToolResultText(responseText), nil
}
