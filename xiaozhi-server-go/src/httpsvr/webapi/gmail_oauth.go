package webapi

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"time"
	"xiaozhi-server-go/src/configs/database"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

const (
	gmailServiceID   = "email"
	gmailServiceType = "email"
)

type gmailOAuthStateClaims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

func gmailOAuthConfig() (*oauth2.Config, error) {
	clientID := os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET")
	redirectURL := os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")
	if clientID == "" || clientSecret == "" || redirectURL == "" {
		return nil, errMissingGoogleOAuthEnv()
	}
	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/gmail.send",
			// Also used by MCP schedule tool (Google Calendar read-only).
			"https://www.googleapis.com/auth/calendar.readonly",
			// Also used by MCP add_schedule tool (Google Calendar event creation).
			"https://www.googleapis.com/auth/calendar.events",
		},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.google.com/o/oauth2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
		},
	}, nil
}

type missingGoogleOAuthEnvError struct{}

func (e missingGoogleOAuthEnvError) Error() string {
	return "missing GOOGLE_OAUTH_CLIENT_ID / GOOGLE_OAUTH_CLIENT_SECRET / GOOGLE_OAUTH_REDIRECT_URL"
}

func errMissingGoogleOAuthEnv() error { return missingGoogleOAuthEnvError{} }

// handleGmailOAuthAuthorizeURL returns the Google OAuth2 authorization URL for the current user.
// @Summary Gmail OAuth authorize URL
// @Description Get Google OAuth2 consent URL for Gmail send
// @Tags User
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /user/gmail/oauth/authorize-url [get]
func (s *DefaultUserService) handleGmailOAuthAuthorizeURL(c *gin.Context) {
	userID := c.GetUint("user_id")
	cfg, err := gmailOAuthConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	claims := gmailOAuthStateClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	state, err := token.SignedString(jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to generate OAuth state",
			"error":   err.Error(),
		})
		return
	}

	authURL := cfg.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "consent"),
	)
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "OAuth authorize URL generated",
		"data": gin.H{
			"auth_url": authURL,
		},
	})
}

// handleGmailOAuthCallback is the public OAuth2 callback that exchanges code and stores refresh_token.
// NOTE: This endpoint is intentionally NOT protected by AuthMiddleware; the user identity is carried in signed state.
// @Summary Gmail OAuth callback
// @Description OAuth2 redirect handler for Gmail authorization
// @Tags User
// @Produce json
// @Router /user/gmail/oauth/callback [get]
func (s *DefaultUserService) handleGmailOAuthCallback(c *gin.Context) {
	// Google may redirect with ?error=access_denied
	if oauthErr := c.Query("error"); oauthErr != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "OAuth authorization failed",
			"error":   oauthErr,
		})
		return
	}

	code := c.Query("code")
	state := c.Query("state")
	if code == "" || state == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Missing code/state",
		})
		return
	}

	cfg, err := gmailOAuthConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	claims := &gmailOAuthStateClaims{}
	parsed, err := jwt.ParseWithClaims(state, claims, func(t *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})
	if err != nil || !parsed.Valid || claims.UserID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid OAuth state",
			"error":   err.Error(),
		})
		return
	}

	ctx := c.Request.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	tok, err := cfg.Exchange(ctx, code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Failed to exchange code",
			"error":   err.Error(),
		})
		return
	}

	// Persist refresh token (required for server-side sending).
	refreshToken := tok.RefreshToken

	WithTx(c, func(tx *gorm.DB) error {
		// If Google did not return a refresh_token (common if already consented),
		// reuse the existing one if present; otherwise ask user to reconnect.
		if refreshToken == "" {
			existing, _ := database.GetServiceCredentialByUserAndService(tx, claims.UserID, gmailServiceID)
			if existing != nil {
				var m map[string]interface{}
				_ = json.Unmarshal([]byte(existing.Credentials), &m)
				if rt, _ := m["refresh_token"].(string); rt != "" {
					refreshToken = rt
				}
			}
		}

		if refreshToken == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Google did not provide a refresh_token; please disconnect and reconnect Gmail",
			})
			return gorm.ErrInvalidData
		}

		credObj := map[string]string{
			"provider":      "gmail",
			"refresh_token": refreshToken,
		}
		credJSON, err := json.Marshal(credObj)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Failed to encode credentials",
				"error":   err.Error(),
			})
			return err
		}

		if err := database.UpsertServiceCredential(tx, claims.UserID, gmailServiceID, gmailServiceType, string(credJSON)); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Failed to store Gmail credentials",
				"error":   err.Error(),
			})
			return err
		}

		// Redirect back to frontend if configured; otherwise return JSON.
		if base := os.Getenv("FRONTEND_BASE_URL"); base != "" {
			c.Redirect(http.StatusFound, base+"/users?gmail=connected")
			return nil
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Gmail connected",
		})
		return nil
	})
}

// handleGmailOAuthStatus returns whether the current user has Gmail OAuth configured.
// @Summary Gmail OAuth status
// @Description Get Gmail OAuth connection status for the current user
// @Tags User
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /user/gmail/oauth/status [get]
func (s *DefaultUserService) handleGmailOAuthStatus(c *gin.Context) {
	userID := c.GetUint("user_id")
	cred, err := database.GetServiceCredentialByUserAndService(database.GetDB(), userID, gmailServiceID)
	if err != nil || cred == nil {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Gmail OAuth status",
			"data": gin.H{
				"connected": false,
			},
		})
		return
	}

	var m map[string]interface{}
	_ = json.Unmarshal([]byte(cred.Credentials), &m)
	rt, _ := m["refresh_token"].(string)
	provider, _ := m["provider"].(string)
	connected := rt != "" && provider == "gmail"

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Gmail OAuth status",
		"data": gin.H{
			"connected": connected,
			"provider":  provider,
		},
	})
}

// handleGmailOAuthDisconnect deletes the stored Gmail OAuth credentials for the current user.
// @Summary Gmail OAuth disconnect
// @Description Disconnect Gmail OAuth for the current user
// @Tags User
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /user/gmail/oauth/disconnect [post]
func (s *DefaultUserService) handleGmailOAuthDisconnect(c *gin.Context) {
	userID := c.GetUint("user_id")
	WithTx(c, func(tx *gorm.DB) error {
		if err := database.DeleteServiceCredential(tx, userID, gmailServiceID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Failed to disconnect Gmail",
				"error":   err.Error(),
			})
			return err
		}
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Gmail disconnected",
		})
		return nil
	})
}
