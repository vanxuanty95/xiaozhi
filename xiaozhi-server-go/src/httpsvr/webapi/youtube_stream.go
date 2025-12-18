package webapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/core/utils"

	"github.com/gin-gonic/gin"
)

// YouTubeStreamService exposes an HTTP endpoint that streams YouTube audio as MP3 bytes.
// This is required for devices that can only decode MP3 frames (e.g. ESP32 Helix MP3 decoder).
type YouTubeStreamService struct {
	logger *utils.Logger
	config *configs.Config
}

func NewYouTubeStreamService(config *configs.Config, logger *utils.Logger) (*YouTubeStreamService, error) {
	return &YouTubeStreamService{
		logger: logger,
		config: config,
	}, nil
}

func (s *YouTubeStreamService) Start(ctx context.Context, engine *gin.Engine, apiGroup *gin.RouterGroup) error {
	apiGroup.GET("/music/youtube/stream.mp3", s.handleStreamMP3)
	s.logger.Info("[YouTube] MP3 streaming route registered: GET /api/music/youtube/stream.mp3")
	return nil
}

type ytDLPFormat struct {
	URL    string `json:"url"`
	Acodec string `json:"acodec"`
	Vcodec string `json:"vcodec"`
	Ext    string `json:"ext"`
}

type ytDLPMetadata struct {
	Title    string        `json:"title"`
	Uploader string        `json:"uploader"`
	Channel  string        `json:"channel"`
	Formats  []ytDLPFormat `json:"formats"`
}

func (s *YouTubeStreamService) resolveDirectAudioURL(ctx context.Context, query string) (directURL, artist, title string, err error) {
	cmd := exec.CommandContext(ctx, "yt-dlp", "-j", query)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, cmdErr := cmd.Output()
	if cmdErr != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", "", "", fmt.Errorf("yt-dlp timed out")
		}
		if se := strings.TrimSpace(stderr.String()); se != "" {
			return "", "", "", fmt.Errorf("yt-dlp failed: %w (stderr: %s)", cmdErr, se)
		}
		return "", "", "", fmt.Errorf("yt-dlp failed: %w", cmdErr)
	}

	var meta ytDLPMetadata
	if err := json.Unmarshal(out, &meta); err != nil {
		return "", "", "", fmt.Errorf("failed to parse yt-dlp output: %w", err)
	}
	if len(meta.Formats) == 0 {
		return "", "", "", fmt.Errorf("yt-dlp returned no formats")
	}

	// Pick best audio-only format (vcodec == "none"), preferring the last match (often highest quality).
	var chosen *ytDLPFormat
	for i := range meta.Formats {
		f := &meta.Formats[i]
		if f.Vcodec == "none" && f.URL != "" {
			chosen = f
		}
	}
	if chosen == nil {
		for i := range meta.Formats {
			f := &meta.Formats[i]
			if f.URL != "" {
				chosen = f
				break
			}
		}
	}
	if chosen == nil || chosen.URL == "" {
		return "", "", "", fmt.Errorf("no usable audio format found")
	}

	title = meta.Title
	if title == "" {
		title = "Unknown Title"
	}
	if meta.Channel != "" {
		artist = meta.Channel
	} else if meta.Uploader != "" {
		artist = meta.Uploader
	} else {
		artist = "Unknown Artist"
	}
	return chosen.URL, artist, title, nil
}

func (s *YouTubeStreamService) handleStreamMP3(c *gin.Context) {
	query := strings.TrimSpace(c.Query("query"))
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "missing required query parameter: query"})
		return
	}

	// Some firmwares will URL-encode the returned audio_url again before requesting it.
	// That leads to query arriving "double encoded" (e.g. ytsearch1%253A...).
	// Decode repeatedly so yt-dlp receives a valid "ytsearch1:<query>" string.
	query = decodeMaybeDoubleEncodedQuery(query)

	normalizedQuery := query
	if !strings.HasPrefix(query, "http://") &&
		!strings.HasPrefix(query, "https://") &&
		!strings.HasPrefix(query, "ytsearch") {
		normalizedQuery = "ytsearch1:" + query
	}

	// Resolve direct audio URL with a short timeout (network + yt-dlp parsing).
	resolveCtx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	directURL, artist, title, err := s.resolveDirectAudioURL(resolveCtx, normalizedQuery)
	if err != nil {
		s.logger.Error("[YouTube] resolveDirectAudioURL failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"status": "error", "message": "failed to resolve YouTube audio"})
		return
	}

	// Transcode to MP3 on-the-fly for MP3-only devices.
	// Note: requires ffmpeg in runtime environment.
	ffmpegArgs := []string{
		"-hide_banner",
		"-loglevel", "error",
		"-i", directURL,
		"-vn",
		"-acodec", "libmp3lame",
		"-b:a", "128k",
		"-f", "mp3",
		"pipe:1",
	}
	cmd := exec.CommandContext(c.Request.Context(), "ffmpeg", ffmpegArgs...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		s.logger.Error("[YouTube] ffmpeg StdoutPipe failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "ffmpeg stdout setup failed"})
		return
	}
	stderr, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		s.logger.Error("[YouTube] ffmpeg start failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "ffmpeg start failed (is ffmpeg installed?)"})
		return
	}

	// Read stderr in background for diagnostics.
	var stderrBuf bytes.Buffer
	doneStderr := make(chan struct{})
	go func() {
		if stderr != nil {
			io.Copy(&stderrBuf, stderr)
		}
		close(doneStderr)
	}()

	c.Header("Content-Type", "audio/mpeg")
	c.Header("Cache-Control", "no-store")
	c.Header("X-YouTube-Title", title)
	c.Header("X-YouTube-Artist", artist)
	c.Status(http.StatusOK)
	if f, ok := c.Writer.(http.Flusher); ok {
		f.Flush()
	}

	_, copyErr := io.Copy(c.Writer, stdout)
	waitErr := cmd.Wait()
	<-doneStderr

	// If client disconnected, copyErr is expected; don't spam logs.
	if copyErr != nil && !errorsIsContextCanceled(c.Request.Context()) {
		s.logger.Warn("[YouTube] stream copy ended: %v", copyErr)
	}
	if waitErr != nil && !errorsIsContextCanceled(c.Request.Context()) {
		se := strings.TrimSpace(stderrBuf.String())
		if se != "" {
			s.logger.Warn("[YouTube] ffmpeg exited with error: %v (stderr: %s)", waitErr, se)
		} else {
			s.logger.Warn("[YouTube] ffmpeg exited with error: %v", waitErr)
		}
	}
}

func errorsIsContextCanceled(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	return ctx.Err() == context.Canceled || ctx.Err() == context.DeadlineExceeded
}

func decodeMaybeDoubleEncodedQuery(q string) string {
	s := strings.TrimSpace(q)
	// Try a few rounds; stop when stable.
	for i := 0; i < 3; i++ {
		decoded, err := url.QueryUnescape(s)
		if err != nil || decoded == s {
			break
		}
		s = decoded
	}
	// If the device encoded the URL (so '+' became %2B), after decoding we may still have '+'.
	// For ytsearch queries, treat '+' as space.
	if strings.HasPrefix(s, "ytsearch") {
		s = strings.ReplaceAll(s, "+", " ")
	}
	return s
}
