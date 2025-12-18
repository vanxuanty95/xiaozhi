package youtubeaudio

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

// Config holds basic settings for the yt-dlp resolver.
type Config struct {
	BinaryPath string        // yt-dlp binary path, e.g. "yt-dlp"
	Timeout    time.Duration // per-call timeout
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BinaryPath: "yt-dlp",
		Timeout:    30 * time.Second,
	}
}

// directAudioFormat represents the minimal fields we care about from yt-dlp JSON.
type directAudioFormat struct {
	URL    string `json:"url"`
	Acodec string `json:"acodec"`
	Vcodec string `json:"vcodec"`
	Ext    string `json:"ext"`
}

// ytDLPMetadata represents the subset of yt-dlp -j output we need.
type ytDLPMetadata struct {
	Title    string              `json:"title"`
	Uploader string              `json:"uploader"`
	Channel  string              `json:"channel"`
	Formats  []directAudioFormat `json:"formats"`
}

// ResolveDirectAudio resolves a YouTube URL or search term into artist, title and direct audio URL.
// query can be a full YouTube URL or a search term. Callers may choose to prepend "ytsearch1:".
func ResolveDirectAudio(ctx context.Context, cfg Config, query string) (artist, title, audioURL string, err error) {
	if query == "" {
		return "", "", "", fmt.Errorf("query cannot be empty")
	}

	// Apply timeout if configured.
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	bin := cfg.BinaryPath
	if bin == "" {
		bin = "yt-dlp"
	}

	// Use -j to output a single JSON object describing the selected video.
	cmd := exec.CommandContext(ctx, bin, "-j", query)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, cmdErr := cmd.Output()
	if cmdErr != nil {
		// Check for context deadline exceeded separately for clearer error messages.
		if ctx.Err() == context.DeadlineExceeded {
			return "", "", "", fmt.Errorf("yt-dlp timed out after %s", cfg.Timeout)
		}
		// Include stderr in error message for better diagnostics
		stderrStr := stderr.String()
		if stderrStr != "" {
			return "", "", "", fmt.Errorf("failed to run yt-dlp: %w (stderr: %s)", cmdErr, stderrStr)
		}
		return "", "", "", fmt.Errorf("failed to run yt-dlp: %w", cmdErr)
	}

	var meta ytDLPMetadata
	if err := json.Unmarshal(output, &meta); err != nil {
		return "", "", "", fmt.Errorf("failed to parse yt-dlp JSON output: %w", err)
	}

	if len(meta.Formats) == 0 {
		return "", "", "", fmt.Errorf("yt-dlp returned no formats")
	}

	// Choose the best audio-only format: where vcodec == "none".
	var chosen *directAudioFormat
	for i := range meta.Formats {
		f := &meta.Formats[i]
		if f.Vcodec == "none" && f.URL != "" {
			// Prefer audio-only formats; keep the last one (usually highest quality) that matches.
			chosen = f
		}
	}

	// Fallback: if no audio-only format, just pick the first with a URL.
	if chosen == nil {
		for i := range meta.Formats {
			f := &meta.Formats[i]
			if f.URL != "" {
				chosen = f
				break
			}
		}
	}

	if chosen == nil {
		return "", "", "", fmt.Errorf("no usable audio format found in yt-dlp output")
	}

	title = meta.Title
	if title == "" {
		title = "Unknown Title"
	}

	// Use channel, uploader, or fallback.
	if meta.Channel != "" {
		artist = meta.Channel
	} else if meta.Uploader != "" {
		artist = meta.Uploader
	} else {
		artist = "Unknown Artist"
	}

	return artist, title, chosen.URL, nil
}
