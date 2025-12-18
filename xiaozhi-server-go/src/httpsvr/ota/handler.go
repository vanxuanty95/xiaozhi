package ota

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/core/utils"
	"xiaozhi-server-go/src/httpsvr/webapi"
	"xiaozhi-server-go/src/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// OtaFirmwareResponse defines OTA firmware interface response structure
type OtaFirmwareResponse struct {
	ServerTime struct {
		Timestamp      int64 `json:"timestamp" example:"1688443200000"`
		TimezoneOffset int   `json:"timezone_offset" example:"480"`
	} `json:"server_time"`
	Firmware struct {
		Version string `json:"version" example:"1.0.3"`
		URL     string `json:"url" example:"/ota_bin/1.0.3.bin"`
	} `json:"firmware"`
	Websocket struct {
		URL string `json:"url" example:"wss://example.com/ota"`
	} `json:"websocket"`
	Activation *ActivationInfo `json:"activation,omitempty"` // Activation information for device pairing
}

// ActivationInfo contains activation code and related information for device pairing
type ActivationInfo struct {
	Message   string `json:"message" example:"Please enter this code in the web interface to bind your device"`
	Code      string `json:"code" example:"123456"`                 // 6-digit numeric activation code
	Challenge string `json:"challenge,omitempty"`                   // Optional challenge string
	TimeoutMs int    `json:"timeout_ms,omitempty" example:"300000"` // Optional timeout in milliseconds (default 5 minutes)
}

// ErrorResponse defines error response structure
type ErrorResponse struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message" example:"Missing device-id"`
}

// HMAC key used for device activation verification
// This matches the key used in the C++ client (ESP32)
var activationHMACKey = []byte{
	0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08,
	0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10,
	0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18,
	0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f, 0x20,
}

// HandleOTARequest handles OTA requests (POST /ota/)
//
// @Summary Device OTA request
// @Description Device initiates OTA upgrade request through this interface, server returns latest firmware information and MQTT/WebSocket connection information.
// @Tags OTA
// @Accept json
// @Produce json
// @Param device-id header string true "Unique device ID, such as MAC address (used to uniquely identify device)"
// @Param client-id header string false "Client ID, used to identify application or user"
// @Param body body ota.OTARequestBody false "Application version information"
// @Success 200 {object} ota.OTAResponse
// @Failure 400 {object} object "Missing required parameters or request body error"
// @Router /ota/ [post]
func (s *DefaultOTAService) HandleOTARequest() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodOptions:
			c.Status(http.StatusOK)
			return
		case http.MethodGet:
			fmt.Println("OTA interface accessed, websocket address:", s.UpdateURL)
			c.String(http.StatusOK, "OTA interface is running, websocket address: "+s.UpdateURL)
			return
		case http.MethodPost:
			s.handlePostOTA(c)
			return
		default:
			c.String(http.StatusMethodNotAllowed, "Unsupported method: %s", c.Request.Method)
		}
	}
}

// Trans2OTARequestBody converts raw request body to OTARequestBody structure
// Mainly used for compatible handling of different request body formats
func (s *DefaultOTAService) Trans2OTARequestBody(raw map[string]interface{}) OTARequestBody {
	var req OTARequestBody
	// Try direct conversion first
	if b, err := json.Marshal(raw); err == nil {
		if err := json.Unmarshal(b, &req); err == nil {
			return req
		} else {
			utils.DefaultLogger.Warn("Failed to convert OTARequestBody: %v", err)
		}
	} else {
		utils.DefaultLogger.Error("OTARequestBody request body JSON encoding failed: %v", err)
	}

	utils.DefaultLogger.Warn("Direct conversion of OTARequestBody failed, attempting field-by-field compatible conversion")
	// If failed, convert field by field for compatibility
	// Application
	if app, ok := raw["application"].(map[string]interface{}); ok {
		if v, ok := app["name"].(string); ok {
			req.Application.Name = v
		}
		if v, ok := app["version"].(string); ok {
			req.Application.Version = v
		}
		if v, ok := app["compile_time"].(string); ok {
			req.Application.CompileTime = v
		}
		if v, ok := app["elf_sha256"].(string); ok {
			req.Application.ElfSHA256 = v
		}
		if v, ok := app["idf_version"].(string); ok {
			req.Application.IDFVersion = v
		}
	}
	// Board
	if board, ok := raw["board"].(map[string]interface{}); ok {
		if v, ok := board["channel"].(float64); ok {
			req.Board.Channel = int(v)
		}
		if v, ok := board["ip"].(string); ok {
			req.Board.IP = v
		}
		if v, ok := board["mac"].(string); ok {
			req.Board.MAC = v
		}
		if v, ok := board["name"].(string); ok {
			req.Board.Name = v
		}
		if v, ok := board["rssi"].(float64); ok {
			req.Board.RSSI = int(v)
		}
		if v, ok := board["ssid"].(string); ok {
			req.Board.SSID = v
		}
		if v, ok := board["type"].(string); ok {
			req.Board.Type = v
		}
	}
	// ChipInfo
	if chip, ok := raw["chip_info"].(map[string]interface{}); ok {
		if v, ok := chip["cores"].(float64); ok {
			req.ChipInfo.Cores = int(v)
		}
		if v, ok := chip["features"].(float64); ok {
			req.ChipInfo.Features = int(v)
		}
		if v, ok := chip["model"].(float64); ok {
			req.ChipInfo.Model = int(v)
		}
		if v, ok := chip["revision"].(float64); ok {
			req.ChipInfo.Revision = int(v)
		}
	}
	if v, ok := raw["chip_model_name"].(string); ok {
		req.ChipModelName = v
	}
	if v, ok := raw["flash_size"].(float64); ok {
		req.FlashSize = v
	}
	if v, ok := raw["language"].(string); ok {
		req.Language = v
	}
	if v, ok := raw["mac_address"].(string); ok {
		req.MacAddress = v
	}
	if v, ok := raw["minimum_free_heap_size"]; ok {
		switch vv := v.(type) {
		case string:
			req.MinimumFreeHeapSize = StringOrNumber(vv)
		case float64:
			req.MinimumFreeHeapSize = StringOrNumber(fmt.Sprintf("%v", vv))
		}
	}
	if ota, ok := raw["ota"].(map[string]interface{}); ok {
		if v, ok := ota["label"].(string); ok {
			req.OTA.Label = v
		}
	}
	if pt, ok := raw["partition_table"].([]interface{}); ok {
		for _, item := range pt {
			if m, ok := item.(map[string]interface{}); ok {
				var p struct {
					Address float64 `json:"address"`
					Label   string  `json:"label"`
					Size    float64 `json:"size"`
					Subtype int     `json:"subtype"`
					Type    int     `json:"type"`
				}
				if v, ok := m["address"].(float64); ok {
					p.Address = v
				}
				if v, ok := m["label"].(string); ok {
					p.Label = v
				}
				if v, ok := m["size"].(float64); ok {
					p.Size = v
				}
				if v, ok := m["subtype"].(float64); ok {
					p.Subtype = int(v)
				}
				if v, ok := m["type"].(float64); ok {
					p.Type = int(v)
				}
				req.PartitionTable = append(req.PartitionTable, p)
			}
		}
	}
	if v, ok := raw["uuid"].(string); ok {
		req.UUID = v
	}
	if v, ok := raw["version"].(float64); ok {
		req.Version = int(v)
	}
	return req
}

// extractDomainFromURL extracts domain from a URL string
func extractDomainFromURL(url string) string {
	if url == "" {
		return ""
	}

	// Remove protocol prefixes
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "ws://")
	url = strings.TrimPrefix(url, "wss://")

	// Split by "/" to get the first part (domain:port)
	parts := strings.Split(url, "/")
	if len(parts) == 0 {
		return ""
	}

	// Remove port if present (e.g., "domain.com:8080" -> "domain.com")
	domain := strings.Split(parts[0], ":")[0]

	// Validate it looks like a domain (contains at least one dot)
	if strings.Contains(domain, ".") {
		return domain
	}

	return ""
}

// getActivationMessage returns localized activation message based on Accept-Language header
func getActivationMessage(acceptLanguage string, cfg *configs.Config, code int) string {
	// Extract domain from config (prefer VisionURL, fallback to Websocket URL)
	domain := extractDomainFromURL(cfg.Web.VisionURL)
	if domain == "" {
		domain = extractDomainFromURL(cfg.Web.Websocket)
	}
	if domain == "" {
		domain = "xiaozhi.vanxuanty.com" // Fallback default
	}

	// Parse Accept-Language header (format: "en-US,en;q=0.9,vi;q=0.8" or "vi_VN" or "zh-CN")
	lang := strings.ToLower(acceptLanguage)
	if lang == "" {
		lang = "en" // Default to English
	}

	// Extract primary language code (handle formats like "en-US", "en_US", "en;q=0.9", etc.)
	langParts := strings.Split(lang, ",")
	if len(langParts) > 0 {
		primaryLang := strings.TrimSpace(langParts[0])
		// Remove quality values and variants
		primaryLang = strings.Split(primaryLang, ";")[0]
		primaryLang = strings.Split(primaryLang, "-")[0]
		primaryLang = strings.Split(primaryLang, "_")[0]
		lang = primaryLang
	}

	// Map of language codes to activation messages
	messages := map[string]string{
		"en": fmt.Sprintf("Enter code in %s: %d", domain, code),       // English
		"zh": fmt.Sprintf("在 %s 输入代码: %d", domain, code),              // Chinese
		"vi": fmt.Sprintf("Nhập mã tại %s: %d", domain, code),         // Vietnamese
		"ja": fmt.Sprintf("%s でコードを入力: %d", domain, code),             // Japanese
		"ko": fmt.Sprintf("%s에서 코드 입력: %d", domain, code),             // Korean
		"es": fmt.Sprintf("Ingrese código en %s: %d", domain, code),   // Spanish
		"fr": fmt.Sprintf("Entrez le code sur %s: %d", domain, code),  // French
		"de": fmt.Sprintf("Code auf %s eingeben: %d", domain, code),   // German
		"it": fmt.Sprintf("Inserisci codice su %s: %d", domain, code), // Italian
		"pt": fmt.Sprintf("Digite o código em %s: %d", domain, code),  // Portuguese
		"ru": fmt.Sprintf("Введите код на %s: %d", domain, code),      // Russian
		"th": fmt.Sprintf("ใส่รหัสที่ %s: %d", domain, code),          // Thai
		"id": fmt.Sprintf("Masukkan kode di %s: %d", domain, code),    // Indonesian
		"ar": fmt.Sprintf(": %dأدخل الرمز في %s", domain, code),       // Arabic
		"hi": fmt.Sprintf("%s पर कोड दर्ज करें: %d", domain, code),    // Hindi
	}

	if msg, exists := messages[lang]; exists {
		return msg
	}

	// Default to English if language not found
	return fmt.Sprintf("Enter code in %s", domain)
}

// @Summary Upload device information to get latest firmware
// @Description After device uploads information, return latest firmware version and download address
// @Tags OTA
// @Accept json
// @Produce json
// @Param device-id header string true "Device ID"
// @Param body body OtaRequest true "Request body"
// @Success 200 {object} OtaFirmwareResponse
// @Failure 400 {object} ErrorResponse
// @Router /ota/ [post]
func (s *DefaultOTAService) handlePostOTA(c *gin.Context) {
	deviceID := c.GetHeader("device-id")
	if deviceID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Success: false, Message: "Missing device-id"})
		return
	}

	var raw map[string]interface{}
	if err := c.ShouldBindJSON(&raw); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Parse failed: " + err.Error()})
		utils.DefaultLogger.Error("Failed to parse OTA request body: %v", err)
		return
	}
	// Compatible conversion to OTARequestBody
	var req OTARequestBody = s.Trans2OTARequestBody(raw)

	clientID := c.GetHeader("client-id")
	client_id := "CGID_test@@@" + strings.Replace(deviceID, ":", "_", -1) + "@@@" + clientID
	version := req.Application.Version
	if version == "" {
		version = "1.0.0"
	}

	otaDir := filepath.Join(".", "ota_bin")
	_ = os.MkdirAll(otaDir, 0755)
	bins, _ := filepath.Glob(filepath.Join(otaDir, "*.bin"))
	firmwareURL := ""
	if len(bins) > 0 {
		sort.Slice(bins, func(i, j int) bool {
			return versionLess(bins[j], bins[i])
		})
		latest := filepath.Base(bins[0])
		version = strings.TrimSuffix(latest, ".bin")
		firmwareURL = "/ota_bin/" + latest
	}
	cfg := configs.Cfg
	updateURL := cfg.Web.Websocket
	deviceName := req.Board.Name
	serialNumber := c.GetHeader("Serial-Number")     // Read Serial-Number header
	acceptLanguage := c.GetHeader("Accept-Language") // Read Accept-Language header
	device := s.CheckAndUpdateDevice(c, cfg, req, deviceID, client_id, deviceName, version)
	resp := OtaFirmwareResponse{}
	now := time.Now()
	resp.ServerTime.Timestamp = now.UnixNano() / 1e6
	// Calculate timezone offset based on language country code (e.g., en_us -> us, vi_vn -> vn)
	resp.ServerTime.TimezoneOffset = utils.GetTimezoneOffsetFromLanguage(req.Language)
	resp.Firmware.Version = version
	resp.Firmware.URL = firmwareURL
	resp.Websocket.URL = updateURL
	if resp.Websocket.URL == "" {
		utils.DefaultLogger.Warn("===========================================================")
		utils.DefaultLogger.Warn("=====  WebSocket URL not configured, OTA service may not work properly =====")
		utils.DefaultLogger.Warn("=====  Please modify configuration and restart service as soon as possible =====")
		utils.DefaultLogger.Warn("===========================================================")
	}

	// Include activation information if device is not bound (has AuthCode)
	if device != nil && device.AuthCode != 0 && device.UserID == nil {
		// Generate challenge for HMAC verification (only if device has serial number)
		challenge := ""
		if serialNumber != "" {
			genChallenge, err := generateChallenge()
			if err != nil {
				utils.DefaultLogger.Error("Failed to generate challenge: %v", err)
			} else {
				challenge = genChallenge
				// Store challenge for verification
				s.challengeMutex.Lock()
				s.challengeStore[deviceID] = challengeInfo{
					challenge:    challenge,
					serialNumber: serialNumber,
					deviceID:     deviceID,
					createdAt:    time.Now(),
				}
				s.challengeMutex.Unlock()
				utils.DefaultLogger.Info("Generated challenge for device %s with serial %s", deviceID, serialNumber)
			}
		}

		// Get localized activation message based on Accept-Language header
		activationMessage := getActivationMessage(acceptLanguage, cfg, device.AuthCode)

		resp.Activation = &ActivationInfo{
			Message:   activationMessage,
			Code:      strconv.Itoa(device.AuthCode),
			Challenge: challenge,
			TimeoutMs: 300000, // 5 minutes timeout
		}
		utils.DefaultLogger.Info("Device activation code provided: %d for device: %s", device.AuthCode, deviceID)
	}

	c.JSON(http.StatusOK, resp)
}
func (s *DefaultOTAService) CheckAndUpdateDevice(
	c *gin.Context,
	cfg *configs.Config,
	req OTARequestBody,
	deviceID, clientID, deviceName, version string,
) *models.Device {
	var resultDevice *models.Device
	webapi.WithTx(c, func(tx *gorm.DB) error {
		// Query whether device is already registered
		device, err := database.FindDeviceByID(tx, deviceID) // Ensure device exists
		if err != nil {
			if device == nil {
				// Check if device was soft deleted
				deleteDevice, err := database.FindDeletedDeviceByID(tx, deviceID)
				if err != nil && err != gorm.ErrRecordNotFound {
					utils.DefaultLogger.Error("Failed to query deleted device: %v", err)
				}
				if deleteDevice != nil {
					// Hard delete
					if err := database.HardDeleteDevice(tx, deleteDevice.DeviceID); err != nil {
						utils.DefaultLogger.Error("Failed to hard delete device: %s, %v", deviceID, err)
						c.JSON(
							http.StatusInternalServerError,
							gin.H{"success": false, "message": "Device status abnormal, please contact administrator" + err.Error()},
						)
						return err
					}
				}
			}

			// Generate AuthCode for device pairing (6-character code)
			authCode, err := generateAuthCode()
			if err != nil {
				utils.DefaultLogger.Error("Failed to generate auth code: %v", err)
				c.JSON(
					http.StatusInternalServerError,
					gin.H{"success": false, "message": "Failed to generate auth code: " + err.Error()},
				)
				return err
			}

			device = &models.Device{
				DeviceID:         deviceID,   // Set device ID
				ClientID:         clientID,   // Set client ID
				Name:             deviceName, // Set device name
				Version:          version,    // Set device version
				RegisterTimeV2:   time.Now(),
				LastActiveTimeV2: time.Now(),
				BoardType:        req.Board.Type,    // Set board type
				ChipModelName:    req.ChipModelName, // Set chip model
				Channel:          req.Board.Channel, // Set WiFi channel
				SSID:             req.Board.SSID,    // Set WiFi SSID
				Language:         req.Language,      // Set language
				OTA:              true,              // Set OTA upgrade support
				AgentID:          nil,               // Initial AgentID is nil
				UserID:           nil,               // Initial UserID is nil, will be set when user binds device
				AuthCode:         authCode,          // Set authentication code for pairing
				AuthStatus:       "pending",         // Set authentication status to pending
			}
			appBytes, _ := json.Marshal(req.Application)
			device.Application = string(appBytes)
			if err := database.AddDevice(tx, device); err != nil { // Save device information
				utils.DefaultLogger.Error("Failed to save device information: %v", err)
				c.JSON(
					http.StatusInternalServerError,
					gin.H{"success": false, "message": "Failed to save device information: " + err.Error()},
				)
				return err
			} else {
				utils.DefaultLogger.Info("New device registered successfully: %s", deviceID)
			}
		}

		// If device exists but is not bound (no UserID) and has no AuthCode, generate one
		if device.UserID == nil && device.AuthCode == 0 {
			authCode, err := generateAuthCode()
			if err != nil {
				utils.DefaultLogger.Error("Failed to generate auth code for existing device: %v", err)
			} else {
				device.AuthCode = authCode
				device.AuthStatus = "pending"
				if err := database.UpdateDevice(tx, device); err != nil {
					utils.DefaultLogger.Error("Failed to update device auth code: %v", err)
				} else {
					utils.DefaultLogger.Info("Generated new auth code for unbound device: %s", deviceID)
				}
			}
		}

		// Update last active time
		device.LastActiveTimeV2 = time.Now()

		appBytes, _ := json.Marshal(req.Application)
		if device.Application != string(appBytes) {
			device.Application = string(appBytes) // Update application information
			if err := database.UpdateDevice(tx, device); err != nil {
				utils.DefaultLogger.Error("Failed to update device application information: %v", err)
			}
		} else {
			// Still update last active time even if application didn't change
			if err := database.UpdateDevice(tx, device); err != nil {
				utils.DefaultLogger.Error("Failed to update device last active time: %v", err)
			}
		}
		resultDevice = device
		return nil
	})
	return resultDevice
}

// HandleFirmwareDownload handles /ota_bin/:filename download
func (s *DefaultOTAService) HandleFirmwareDownload() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Support previous /ota_bin/:filename path, also compatible with wildcard /ota_bin/*filepath
		// Try to read wildcard parameter first, otherwise read old parameter name
		reqPath := c.Param("filepath")

		if reqPath == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid file path"})
			return
		}

		clean := path.Clean(reqPath)
		clean = strings.TrimPrefix(clean, "/")
		if strings.Contains(clean, "..") {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid file path"})
			return
		}

		p := filepath.Join("ota_bin", filepath.FromSlash(clean))
		//fmt.Println("Firmware download requested:", clean, "full path:", p)

		fi, err := os.Stat(p)
		if err != nil || fi.IsDir() {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "file not found"})
			return
		}

		c.Header("Content-Type", "application/octet-stream")
		// Use gin's File to handle range requests and efficient transmission
		c.File(p)
	}
}

// Compare two version numbers semantically a < b
func versionLess(a, b string) bool {
	av := strings.Split(strings.TrimSuffix(filepath.Base(a), ".bin"), ".")
	bv := strings.Split(strings.TrimSuffix(filepath.Base(b), ".bin"), ".")

	maxLen := len(av)
	if len(bv) > maxLen {
		maxLen = len(bv)
	}

	for i := 0; i < maxLen; i++ {
		var ai, bi int
		if i < len(av) {
			ai, _ = strconv.Atoi(av[i])
		}
		if i < len(bv) {
			bi, _ = strconv.Atoi(bv[i])
		}
		if ai != bi {
			return ai < bi
		}
	}
	return false
}

// generateChallenge generates a random challenge string for HMAC verification
func generateChallenge() (string, error) {
	// Generate 16 random bytes (128 bits) for challenge
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate challenge: %w", err)
	}

	// Encode to hex string
	challenge := hex.EncodeToString(bytes)
	return challenge, nil
}

// ActivationPayload represents the activation request payload from device
type ActivationPayload struct {
	Algorithm    string `json:"algorithm"`
	SerialNumber string `json:"serial_number"`
	Challenge    string `json:"challenge"`
	HMAC         string `json:"hmac"`
}

// HandleActivate handles device activation via challenge/response
// @Summary Activate device using challenge/response
// @Description Device sends activation payload with HMAC signature to activate and bind automatically
// @Tags OTA
// @Accept json
// @Produce json
// @Param Serial-Number header string false "Device serial number"
// @Param Device-Id header string false "Device ID"
// @Param body body ActivationPayload true "Activation payload"
// @Success 200 {object} map[string]interface{} "Activation successful"
// @Success 202 {object} map[string]interface{} "Activation pending (timeout)"
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 404 {object} map[string]interface{} "Device or challenge not found"
// @Failure 403 {object} map[string]interface{} "Verification failed"
// @Router /ota/activate [post]
func (s *DefaultOTAService) HandleActivate() gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.GetHeader("Device-Id")

		var payload ActivationPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid activation payload: " + err.Error()})
			return
		}

		// Validate payload
		if payload.Algorithm != "hmac-sha256" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported algorithm"})
			return
		}

		if payload.SerialNumber == "" || payload.Challenge == "" || payload.HMAC == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required fields"})
			return
		}

		// Find challenge info
		s.challengeMutex.RLock()
		var challengeInfo challengeInfo
		var found bool

		// Try to find by deviceID first, then by serial number
		if deviceID != "" {
			if info, exists := s.challengeStore[deviceID]; exists {
				challengeInfo = info
				found = true
			}
		}

		if !found {
			// Search by serial number
			for _, info := range s.challengeStore {
				if info.serialNumber == payload.SerialNumber && info.challenge == payload.Challenge {
					challengeInfo = info
					found = true
					deviceID = info.deviceID
					break
				}
			}
		}

		s.challengeMutex.RUnlock()

		if !found {
			utils.DefaultLogger.Warn("Challenge not found for serial: %s, challenge: %s", payload.SerialNumber, payload.Challenge)
			c.JSON(http.StatusNotFound, gin.H{"error": "Challenge not found or expired"})
			return
		}

		// Verify challenge matches
		if challengeInfo.challenge != payload.Challenge {
			c.JSON(http.StatusForbidden, gin.H{"error": "Challenge mismatch"})
			return
		}

		// Verify serial number matches
		if challengeInfo.serialNumber != payload.SerialNumber {
			c.JSON(http.StatusForbidden, gin.H{"error": "Serial number mismatch"})
			return
		}

		// Verify HMAC signature
		// The C++ client calculates HMAC-SHA256 of the challenge using the activation key
		mac := hmac.New(sha256.New, activationHMACKey)
		mac.Write([]byte(payload.Challenge))
		expectedHMACBytes := mac.Sum(nil)

		// Decode the received HMAC hex string
		receivedHMACBytes, err := hex.DecodeString(strings.ToLower(payload.HMAC))
		if err != nil {
			utils.DefaultLogger.Warn("Invalid HMAC format from device %s: %v", deviceID, err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid HMAC format"})
			return
		}

		// Compare HMACs using constant-time comparison to prevent timing attacks
		if !hmac.Equal(expectedHMACBytes, receivedHMACBytes) {
			utils.DefaultLogger.Warn("HMAC verification failed for device %s", deviceID)
			c.JSON(http.StatusForbidden, gin.H{"error": "HMAC verification failed"})
			return
		}

		// Find device
		device, err := database.FindDeviceByID(database.GetDB(), deviceID)
		if err != nil {
			utils.DefaultLogger.Error("Device not found: %s, error: %v", deviceID, err)
			c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
			return
		}

		// Activation is only allowed for devices already bound to a user.
		// Previously this auto-bound to the admin's first agent; now we require
		// an explicit bind so the caller gets a clear error.
		if device.UserID == nil {
			utils.DefaultLogger.Info("Device %s activation rejected: device not bound", deviceID)
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "Device not bound",
				"message": "Bind the device to a user before activation",
			})
			return
		}

		// Remove challenge from store after successful verification
		s.challengeMutex.Lock()
		delete(s.challengeStore, deviceID)
		s.challengeMutex.Unlock()

		utils.DefaultLogger.Info("Device %s activation verified successfully, bound to user %d", deviceID, *device.UserID)
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "Device activation verified successfully"})
	}
}

// generateAuthCode generates a 6-digit numeric code for device pairing (100000-999999)
func generateAuthCode() (int, error) {
	// Generate random number between 100000 and 999999 (6 digits)
	min := 100000
	max := 999999

	// Generate random bytes and convert to number in range
	bytes := make([]byte, 4)
	if _, err := rand.Read(bytes); err != nil {
		return 0, fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Convert bytes to uint32 and scale to range
	randomUint32 := uint32(bytes[0])<<24 | uint32(bytes[1])<<16 | uint32(bytes[2])<<8 | uint32(bytes[3])
	code := min + int(randomUint32)%(max-min+1)

	return code, nil
}
