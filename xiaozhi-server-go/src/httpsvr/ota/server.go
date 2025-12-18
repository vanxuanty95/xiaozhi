package ota

import (
	"context"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type DefaultOTAService struct {
	UpdateURL      string
	challengeStore map[string]challengeInfo // deviceID -> challenge info
	challengeMutex sync.RWMutex
}

type challengeInfo struct {
	challenge    string
	serialNumber string
	deviceID     string
	createdAt    time.Time
}

// NewDefaultOTAService constructor
func NewDefaultOTAService(updateURL string) *DefaultOTAService {
	return &DefaultOTAService{
		UpdateURL:      updateURL,
		challengeStore: make(map[string]challengeInfo),
	}
}

// Start register OTA related routes
func (s *DefaultOTAService) Start(ctx context.Context, engine *gin.Engine, apiGroup *gin.RouterGroup) error {

	apiGroup.Any("/ota/", s.HandleOTARequest())
	apiGroup.POST("/ota/activate", s.HandleActivate())

	apiGroup.GET("/ota_bin/*filepath", s.HandleFirmwareDownload())

	// Start cleanup goroutine for expired challenges
	go s.cleanupExpiredChallenges(ctx)

	return nil
}

// cleanupExpiredChallenges removes challenges older than 10 minutes
func (s *DefaultOTAService) cleanupExpiredChallenges(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.challengeMutex.Lock()
			now := time.Now()
			for deviceID, info := range s.challengeStore {
				if now.Sub(info.createdAt) > 10*time.Minute {
					delete(s.challengeStore, deviceID)
				}
			}
			s.challengeMutex.Unlock()
		}
	}
}
