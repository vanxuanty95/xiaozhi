package webapi

import (
	"fmt"
	"time"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/core/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

type JWTClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

var jwtSecret = []byte("xiaozhi_jwt_secret")

// AuthMiddleware common authentication middleware
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apikey := c.GetHeader("AuthorToken")
		if apikey != "" {
			// If API Token is provided, verify directly
			if apikey != configs.Cfg.Server.Token {
				utils.DefaultLogger.Error("Invalid API Token %s", apikey)
			} else {
				utils.DefaultLogger.Info("API Token verified, but OpenID not set, validating user_id and username")
				// Check if user_id and username are set
				userID, exists := c.Get("user_id")
				if !exists {
					utils.DefaultLogger.Error("API Token verified, but user_id not set")
					c.JSON(401, gin.H{"status": "error", "message": "user_id must be set"})
					c.Abort()
					return
				}
				username, exists := c.Get("username")
				if !exists {
					utils.DefaultLogger.Error("API Token verified, but username not set")
					c.JSON(401, gin.H{"status": "error", "message": "username must be set"})
					c.Abort()
					return
				}
				// Verify if user_id and username match
				user, err := database.GetUserByID(database.GetDB(), userID.(uint))
				if err != nil || user == nil || user.Username != username.(string) {
					utils.DefaultLogger.Error("API Token verified, but user_id and username do not match")
					c.JSON(401, gin.H{"status": "error", "message": "user_id and username do not match"})
					c.Abort()
					return
				}
				// Authentication passed, set context
				c.Set("user_id", userID)
				c.Set("username", username)
				c.Next()
				return
			}
		}

		token := c.GetHeader("Authorization")
		if token == "" {
			utils.DefaultLogger.Error("Authentication token not provided")
			c.JSON(401, gin.H{"status": "error", "message": "Authentication token not provided"})
			c.Abort()
			return
		}
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}
		claims, err := VerifyJWT(token)
		if err != nil {
			utils.DefaultLogger.Error("Invalid token: %v", err)
			c.JSON(401, gin.H{"status": "error", "message": "Invalid token"})
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

// AdminMiddleware administrator permission middleware
// Allow observer role read-only access to GET requests, non-GET requests still require admin
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Assume user_id has been written by authentication middleware
		userID, exists := c.Get("user_id")
		if !exists {
			fmt.Println("Not authenticated")
			c.JSON(401, gin.H{"status": "error", "message": "Not authenticated"})
			c.Abort()
			return
		}
		user, err := database.GetUserByID(database.GetDB(), userID.(uint))
		if err != nil || user == nil {
			fmt.Println("Insufficient permissions, user information not found")
			c.JSON(403, gin.H{"status": "error", "message": "Insufficient permissions"})
			c.Abort()
			return
		}
		// Allow read-only observer access to GET requests, but non-GET methods still require admin permissions
		method := c.Request.Method
		if method == "GET" {
			if user.Role == "admin" || user.Role == "observer" {
				c.Next()
				return
			}
			fmt.Println("Insufficient permissions, must be admin or observer account (read-only)")
			c.JSON(403, gin.H{"status": "error", "message": "Please use admin or observer account for viewing operations"})
			c.Abort()
			return
		}
		// Non-GET methods only allow admin
		if user.Role != "admin" {
			fmt.Println("Insufficient permissions, must be admin account")
			c.JSON(403, gin.H{"status": "error", "message": "Please use admin account for operations"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// GenerateJWT generates JWT
func GenerateJWT(userID uint, username string) (string, error) {
	claims := JWTClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// VerifyJWT verifies JWT
func VerifyJWT(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&JWTClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		},
	)
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrInvalidKey
}
