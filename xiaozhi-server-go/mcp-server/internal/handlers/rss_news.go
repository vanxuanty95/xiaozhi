package handlers

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"xiaozhi-mcp-server/pkg/rss"

	"github.com/mark3labs/mcp-go/mcp"
)

// RSSNewsHandler handles RSS news feed requests
type RSSNewsHandler struct{}

// NewRSSNewsHandler creates a new RSS news handler
func NewRSSNewsHandler() *RSSNewsHandler {
	return &RSSNewsHandler{}
}

// isTrustedURL checks if the provided URL is in the trusted list
func (h *RSSNewsHandler) isTrustedURL(rssURL string, trustedURLs []string) bool {
	// If no trusted URLs configured, allow all (backward compatible)
	if len(trustedURLs) == 0 {
		log.Printf("[Handler] 📰 RSSNewsHandler: No trusted URLs configured, allowing all URLs")
		return true
	}

	// Parse the provided URL
	parsedURL, err := url.Parse(rssURL)
	if err != nil {
		log.Printf("[Handler] ⚠️ RSSNewsHandler: Invalid URL format: %v", err)
		return false
	}

	// Check against trusted URLs
	for _, trustedURL := range trustedURLs {
		trustedURL = strings.TrimSpace(trustedURL)
		if trustedURL == "" {
			continue
		}

		trustedParsed, err := url.Parse(trustedURL)
		if err != nil {
			log.Printf("[Handler] ⚠️ RSSNewsHandler: Invalid trusted URL format: %s, error: %v", trustedURL, err)
			continue
		}

		// Exact match
		if parsedURL.String() == trustedParsed.String() {
			log.Printf("[Handler] ✅ RSSNewsHandler: URL is trusted (exact match)")
			return true
		}

		// Domain match (if trusted URL is just a domain)
		if parsedURL.Host == trustedParsed.Host {
			log.Printf("[Handler] ✅ RSSNewsHandler: URL is trusted (domain match: %s)", parsedURL.Host)
			return true
		}

		// Prefix match (if trusted URL is a prefix)
		if strings.HasPrefix(parsedURL.String(), trustedURL) {
			log.Printf("[Handler] ✅ RSSNewsHandler: URL is trusted (prefix match)")
			return true
		}
	}

	log.Printf("[Handler] ❌ RSSNewsHandler: URL is not in trusted list: %s", rssURL)
	return false
}

// Name returns the tool name
func (h *RSSNewsHandler) Name() string {
	return "read_news_from_rss"
}

// Description returns the tool description
func (h *RSSNewsHandler) Description() string {
	return "Read and retrieve news articles from an RSS feed URL"
}

// InputSchema returns the JSON schema for tool parameters
func (h *RSSNewsHandler) InputSchema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"rss_url": map[string]interface{}{
				"type":        "string",
				"description": "RSS feed URL to read from",
			},
			"limit": map[string]interface{}{
				"type":        "number",
				"description": "Maximum number of articles to retrieve (default: 10)",
			},
			"format": map[string]interface{}{
				"type":        "string",
				"description": "Response format - 'summary' or 'full' (default: 'summary')",
				"enum":        []string{"summary", "full"},
			},
		},
		Required: []string{"rss_url"},
	}
}

// Handle executes the RSS news reading tool
func (h *RSSNewsHandler) Handle(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Printf("[Handler] 📰 RSSNewsHandler: Starting to read RSS feed")

	// Extract trusted URLs from args (passed by main server from database)
	var trustedURLs []string
	if trustedURLsInterface, ok := args["_trusted_urls"]; ok {
		if trustedURLsArray, ok := trustedURLsInterface.([]interface{}); ok {
			trustedURLs = make([]string, 0, len(trustedURLsArray))
			for _, urlInterface := range trustedURLsArray {
				if urlStr, ok := urlInterface.(string); ok && urlStr != "" {
					trustedURLs = append(trustedURLs, strings.TrimSpace(urlStr))
				}
			}
		} else if trustedURLsArray, ok := trustedURLsInterface.([]string); ok {
			trustedURLs = trustedURLsArray
		}
	}

	// Remove trusted URLs from args to avoid exposing them in logs
	delete(args, "_trusted_urls")

	rssURL, _ := args["rss_url"].(string)
	if rssURL == "" {
		log.Printf("[Handler] ❌ RSSNewsHandler: Missing required parameter: rss_url")
		return mcp.NewToolResultError("Missing required parameter: rss_url"), nil
	}

	// Validate URL against trusted list
	if !h.isTrustedURL(rssURL, trustedURLs) {
		log.Printf("[Handler] ❌ RSSNewsHandler: URL not trusted: %s", rssURL)
		if len(trustedURLs) > 0 {
			trustedList := strings.Join(trustedURLs, ", ")
			return mcp.NewToolResultError(
				fmt.Sprintf("The RSS URL '%s' is not in the trusted list. "+
					"Please use one of the following trusted URLs: %s", rssURL, trustedList)), nil
		}
		return mcp.NewToolResultError(
			fmt.Sprintf("The RSS URL '%s' is not trusted. Please contact administrator to add it to the trusted list.", rssURL)), nil
	}

	limit := 10
	if limitVal, ok := args["limit"].(float64); ok {
		limit = int(limitVal)
	}
	format := "summary"
	if formatVal, ok := args["format"].(string); ok && formatVal != "" {
		format = formatVal
	}
	log.Printf("[Handler] 📰 RSSNewsHandler: Parameters - URL: %s, Limit: %d, Format: %s", rssURL, limit, format)

	log.Printf("[Handler] 📰 RSSNewsHandler: Creating RSS client")
	// Create RSS client
	rssClient := rss.NewClient()

	log.Printf("[Handler] 📰 RSSNewsHandler: Fetching news from RSS feed")
	// Fetch news
	articles, err := rssClient.FetchNews(rssURL, limit)
	if err != nil {
		log.Printf("[Handler] ❌ RSSNewsHandler: Failed to fetch RSS feed: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to fetch RSS feed: %v", err)), nil
	}

	log.Printf("[Handler] 📰 RSSNewsHandler: Fetched %d article(s) from RSS feed", len(articles))

	if len(articles) == 0 {
		log.Printf("[Handler] 📰 RSSNewsHandler: No articles found in RSS feed")
		return mcp.NewToolResultText("No articles found in RSS feed."), nil
	}

	log.Printf("[Handler] 📰 RSSNewsHandler: Formatting response for %d article(s) (format: %s)", len(articles), format)
	// Format response
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d article(s) from RSS feed:\n\n", len(articles)))

	for i, article := range articles {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, article.Title))
		//sb.WriteString(fmt.Sprintf("   Link: %s\n", article.Link))
		if !article.Published.IsZero() {
			sb.WriteString(fmt.Sprintf("   Published: %s\n", article.Published.Format(time.RFC822)))
		}
		if article.Author != "" {
			sb.WriteString(fmt.Sprintf("   Author: %s\n", article.Author))
		}
		if format == "full" && article.Description != "" {
			sb.WriteString(fmt.Sprintf("   Description: %s\n", article.Description))
		} else if format == "summary" && article.Description != "" {
			desc := article.Description
			if len(desc) > 200 {
				desc = desc[:200] + "..."
			}
			//sb.WriteString(fmt.Sprintf("   Summary: %s\n", desc))
		}
		sb.WriteString("\n")
	}

	log.Printf("[Handler] ✅ RSSNewsHandler: Successfully formatted RSS news response")
	return mcp.NewToolResultText(sb.String()), nil
}
