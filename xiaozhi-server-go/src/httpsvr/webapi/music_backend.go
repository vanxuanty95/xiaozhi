package webapi

import (
	"context"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/core/utils"

	"github.com/gin-gonic/gin"
)

// MusicBackendService implements the device music HTTP backend.
// Device tool self.music.play_song will call:
//
//	GET <music_base_url>/stream_pcm?song=...&artist=...
//
// and expects JSON: {artist,title,audio_url,lyric_url}
type MusicBackendService struct {
	logger *utils.Logger
	config *configs.Config
}

func NewMusicBackendService(config *configs.Config, logger *utils.Logger) (*MusicBackendService, error) {
	return &MusicBackendService{
		logger: logger,
		config: config,
	}, nil
}

func (s *MusicBackendService) Start(ctx context.Context, engine *gin.Engine, apiGroup *gin.RouterGroup) error {
	// Firmware typically hits /stream_pcm without /api prefix.
	engine.GET("/stream_pcm", s.handleStreamPCM)
	// Also expose under /api for convenience/testing.
	apiGroup.GET("/stream_pcm", s.handleStreamPCM)

	// Serve local MP3 files from ./music via /audio/<filename>.
	engine.GET("/audio/*filepath", s.handleAudioFile)

	s.logger.Info("[Music] HTTP backend routes registered: GET /stream_pcm, GET /audio/*")
	return nil
}

func (s *MusicBackendService) isAuthorized(c *gin.Context) bool {
	// For maximum firmware compatibility, do not enforce auth for the music backend endpoints.
	// (Many devices fetch /stream_pcm and /audio without any auth headers/query.)
	return true
}

func (s *MusicBackendService) handleStreamPCM(c *gin.Context) {
	if !s.isAuthorized(c) {
		c.Status(http.StatusUnauthorized)
		return
	}

	song := strings.TrimSpace(c.Query("song"))
	artist := strings.TrimSpace(c.Query("artist"))

	if song == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"artist":    artist,
			"title":     "",
			"audio_url": "",
			"lyric_url": "",
		})
		return
	}

	// YouTube mode: accept either a URL or a yt-dlp search prefix.
	isYouTubeQuery := strings.HasPrefix(song, "http://") ||
		strings.HasPrefix(song, "https://") ||
		strings.HasPrefix(song, "ytsearch")

	// Local first (default behavior).
	if !isYouTubeQuery {
		if filePath, title, err := utils.GetMusicFilePathFuzzy(song); err == nil && filePath != "" {
			base := filepath.Base(filePath) // keep extension (e.g. .mp3)
			audioURL := "/audio/" + url.PathEscape(base)
			c.JSON(http.StatusOK, gin.H{
				"artist":    artist,
				"title":     title,
				"audio_url": audioURL,
				"lyric_url": "",
			})
			return
		}
	}

	// YouTube fallback: return an MP3 streaming URL.
	normalized := song
	if !strings.HasPrefix(song, "http://") &&
		!strings.HasPrefix(song, "https://") &&
		!strings.HasPrefix(song, "ytsearch") {
		normalized = "ytsearch1:" + song
	}

	// Use %20 (not '+') for spaces to reduce firmware double-encoding issues.
	// IMPORTANT: do NOT pass this through url.Values again (that would double-encode).
	queryEsc := url.QueryEscape(normalized)
	queryEsc = strings.ReplaceAll(queryEsc, "+", "%20")
	audioURL := "/api/music/youtube/stream.mp3?query=" + queryEsc

	title := song
	c.JSON(http.StatusOK, gin.H{
		"artist":    artist,
		"title":     title,
		"audio_url": audioURL,
		"lyric_url": "",
	})
}

func (s *MusicBackendService) handleAudioFile(c *gin.Context) {
	if !s.isAuthorized(c) {
		c.Status(http.StatusUnauthorized)
		return
	}

	rel := strings.TrimPrefix(c.Param("filepath"), "/")
	if rel == "" {
		c.Status(http.StatusNotFound)
		return
	}

	// Only allow flat filenames under ./music (no subdirs).
	if strings.Contains(rel, "/") || strings.Contains(rel, "\\") || strings.Contains(rel, "..") {
		c.Status(http.StatusBadRequest)
		return
	}

	// Serve from the local music directory.
	full := filepath.Join("./music", rel)
	c.File(full)
}
