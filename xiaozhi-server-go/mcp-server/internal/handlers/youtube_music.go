package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"xiaozhi-mcp-server/pkg/youtubeaudio"

	"github.com/mark3labs/mcp-go/mcp"
)

// YouTubeMusicHandler resolves a YouTube URL or search term into a direct audio stream URL.
type YouTubeMusicHandler struct {
	cfg youtubeaudio.Config
}

// NewYouTubeMusicHandler creates a new YouTubeMusicHandler with default config.
func NewYouTubeMusicHandler() *YouTubeMusicHandler {
	return &YouTubeMusicHandler{
		cfg: youtubeaudio.DefaultConfig(),
	}
}

// Name returns the tool name.
func (h *YouTubeMusicHandler) Name() string {
	return "play_youtube_music"
}

// Description returns the tool description.
func (h *YouTubeMusicHandler) Description() string {
	return "Resolve a YouTube URL or search term into a direct audio stream URL that can be played by the device."
}

// InputSchema returns the JSON schema for tool parameters.
func (h *YouTubeMusicHandler) InputSchema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"query": map[string]interface{}{
				"type":        "string",
				"description": "YouTube URL or search term. For better control, caller may pass 'ytsearch1:<query>'.",
			},
			"artist_hint": map[string]interface{}{
				"type":        "string",
				"description": "Optional artist hint to use if YouTube metadata does not contain a channel/uploader.",
			},
		},
		Required: []string{"query"},
	}
}

// Handle executes the YouTube music tool.
func (h *YouTubeMusicHandler) Handle(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	rawQuery, ok := args["query"]
	if !ok {
		return mcp.NewToolResultError("missing required parameter: query"), nil
	}

	query, ok := rawQuery.(string)
	if !ok || query == "" {
		return mcp.NewToolResultError("parameter 'query' must be a non-empty string"), nil
	}

	artistHint := ""
	if v, ok := args["artist_hint"]; ok {
		if s, ok := v.(string); ok {
			artistHint = s
		}
	}

	// Auto-prepend ytsearch1: if query doesn't look like a URL or already has a ytsearch prefix
	normalizedQuery := query
	if !strings.HasPrefix(query, "http://") &&
		!strings.HasPrefix(query, "https://") &&
		!strings.HasPrefix(query, "ytsearch") {
		normalizedQuery = "ytsearch1:" + query
		log.Printf("[Handler] 🎵 YouTubeMusicHandler: auto-prefixed search query: %s -> %s", query, normalizedQuery)
	} else {
		log.Printf("[Handler] 🎵 YouTubeMusicHandler: resolving query: %s", query)
	}

	artist, title, audioURL, err := youtubeaudio.ResolveDirectAudio(ctx, h.cfg, normalizedQuery)
	if err != nil {
		log.Printf("[Handler] ❌ YouTubeMusicHandler: failed to resolve audio: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to resolve YouTube audio: %v", err)), nil
	}

	if artist == "Unknown Artist" && artistHint != "" {
		artist = artistHint
	}

	// Build structured JSON object for the result.
	result := map[string]interface{}{
		"artist":    artist,
		"title":     title,
		"audio_url": audioURL,
		"lyric_url": "",
	}

	// Marshal structured data to JSON text so existing callers can parse it.
	data, err := json.Marshal(result)
	if err != nil {
		log.Printf("[Handler] ❌ YouTubeMusicHandler: failed to marshal result: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("failed to encode YouTube result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(data)), nil
}
