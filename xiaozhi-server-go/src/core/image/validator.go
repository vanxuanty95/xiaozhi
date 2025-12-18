package image

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"strings"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/core/utils"

	_ "image/gif"  // Register GIF decoder
	_ "image/jpeg" // Register JPEG decoder
	_ "image/png"  // Register PNG decoder

	_ "golang.org/x/image/webp" // Register WEBP decoder
)

// ImageSecurityValidator image security validator
type ImageSecurityValidator struct {
	config *configs.SecurityConfig
	logger *utils.Logger
}

// NewImageSecurityValidator creates a new image security validator
func NewImageSecurityValidator(
	config *configs.SecurityConfig,
	logger *utils.Logger,
) *ImageSecurityValidator {
	return &ImageSecurityValidator{
		config: config,
		logger: logger,
	}
}

// Image format magic number signatures - Fixed JPEG format validation
var imageSignatures = map[string][]byte{
	"jpeg": {0xFF, 0xD8}, // JPEG files only need the first two bytes
	"jpg":  {0xFF, 0xD8}, // Same as JPEG
	"png":  {0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A},
	"gif":  {0x47, 0x49, 0x46, 0x38},
	"webp": {0x52, 0x49, 0x46, 0x46}, // RIFF, needs further checking for WEBP identifier
	"bmp":  {0x42, 0x4D},
}

// ValidateImageData validates image data
func (v *ImageSecurityValidator) ValidateImageData(imageData ImageData) ValidationResult {
	result := ValidationResult{IsValid: false}

	var imageBytes []byte
	var err error

	// Get image bytes based on data type
	if imageData.Data != "" {
		// Base64 data
		imageBytes, err = base64.StdEncoding.DecodeString(imageData.Data)
		if err != nil {
			result.Error = fmt.Errorf("base64 decoding failed: %v", err)
			result.SecurityRisk = "Invalid base64 data"
			return result
		}
	} else {
		result.Error = fmt.Errorf("Missing image data")
		return result
	}

	// Perform deep validation
	return v.deepValidateImage(imageBytes, imageData.Format)
}

// deepValidateImage deep validates image - optimized validation strategy
func (v *ImageSecurityValidator) deepValidateImage(
	data []byte,
	declaredFormat string,
) ValidationResult {
	result := ValidationResult{IsValid: false}

	// 1. Basic size check
	if int64(len(data)) > v.config.MaxFileSize {
		result.Error = fmt.Errorf(
			"File size limit exceeded: %d bytes, maximum allowed: %d bytes",
			len(data),
			v.config.MaxFileSize,
		)
		result.SecurityRisk = "File too large, possible DoS attack"
		v.logger.Warn("Detected oversized file", map[string]interface{}{
			"size":     len(data),
			"max_size": v.config.MaxFileSize,
			"format":   declaredFormat,
		})
		return result
	}

	// 2. Format support check
	if declaredFormat != "" && !v.isFormatAllowed(declaredFormat) {
		result.Error = fmt.Errorf("Unsupported format: %s", declaredFormat)
		result.SecurityRisk = "Using disallowed format"
		return result
	}

	// 3. Malicious content detection
	if v.config.EnableDeepScan && v.scanForMaliciousContent(data) {
		result.Error = fmt.Errorf("Detected potential malicious content")
		result.SecurityRisk = "May contain malicious payload"
		v.logger.Warn("Detected suspicious content", map[string]interface{}{
			"format": declaredFormat,
			"size":   len(data),
		})
		return result
	}

	// 4. Try decoding image to get detailed information (this is the most reliable validation method)
	decodeResult := v.validateImageDecoding(data, declaredFormat)
	if !decodeResult.IsValid {
		// Image decoding failed, check if file header matches
		if declaredFormat != "" && !v.validateFileSignature(data, declaredFormat) {
			// Log warning but don't fail directly, some images may have slightly different formats but still be valid
			v.logger.Warn("File header validation failed, but continuing to try decoding", map[string]interface{}{
				"declared_format": declaredFormat,
				"actual_header":   fmt.Sprintf("%x", data[:min(len(data), 16)]),
			})
		}
		return decodeResult
	}

	// Image decoding successful, validation passed
	return decodeResult
}

// validateFileSignature validates file header signature
func (v *ImageSecurityValidator) validateFileSignature(data []byte, format string) bool {
	signature, exists := imageSignatures[strings.ToLower(format)]
	if !exists {
		return false
	}

	if len(data) < len(signature) {
		return false
	}

	// Check if file header matches
	for i, b := range signature {
		if data[i] != b {
			return false
		}
	}

	// WEBP needs additional validation
	if strings.ToLower(format) == "webp" && len(data) >= 12 {
		webpSignature := data[8:12]
		return bytes.Equal(webpSignature, []byte("WEBP"))
	}

	return true
}

// isFormatAllowed checks if format is allowed
func (v *ImageSecurityValidator) isFormatAllowed(format string) bool {
	formatLower := strings.ToLower(format)
	for _, allowedFormat := range v.config.AllowedFormats {
		if strings.ToLower(allowedFormat) == formatLower {
			return true
		}
	}
	return false
}

// scanForMaliciousContent scans for malicious content - optimized to be smarter and more lenient
func (v *ImageSecurityValidator) scanForMaliciousContent(data []byte) bool {
	// First try to verify if this is a real image file
	// If it can be decoded as an image normally, then even if it contains some suspicious byte sequences, it's likely safe
	reader := bytes.NewReader(data)
	if _, _, err := image.DecodeConfig(reader); err == nil {
		v.logger.Debug("File can be decoded as image normally, skipping most malicious content detection")
		// For images that can be decoded normally, only perform basic checks
		return v.basicSecurityCheck(data)
	}

	v.logger.Info("File cannot be decoded as standard image format, performing full security check")
	return v.fullSecurityCheck(data)
}

// basicSecurityCheck performs basic security check on images that can be decoded normally
func (v *ImageSecurityValidator) basicSecurityCheck(data []byte) bool {
	// Only check for the most obvious threats: executable file signatures at the beginning of the file
	executableSignatures := [][]byte{
		{0x4D, 0x5A},             // PE file header (MZ) - must be at file beginning
		{0x7F, 0x45, 0x4C, 0x46}, // ELF file header - must be at file beginning
	}

	signatureNames := []string{"PE", "ELF"}

	for i, signature := range executableSignatures {
		if bytes.HasPrefix(data, signature) {
			v.logger.Warn("Detected executable file signature at file beginning", map[string]interface{}{
				"signature_type": signatureNames[i],
				"signature_hex":  fmt.Sprintf("%x", signature),
			})
			return true
		}
	}

	// Check for script content in SVG
	dataStr := string(data)
	if strings.Contains(strings.ToLower(dataStr), "<svg") {
		return v.checkSVGScripts(dataStr)
	}

	v.logger.Debug("Basic security check passed")
	return false
}

// fullSecurityCheck performs full security check on files that cannot be decoded
func (v *ImageSecurityValidator) fullSecurityCheck(data []byte) bool {
	// Check executable file signatures - only at file beginning
	executableSignatures := [][]byte{
		{0x4D, 0x5A},             // PE file header (MZ)
		{0x7F, 0x45, 0x4C, 0x46}, // ELF file header
		{0xCA, 0xFE, 0xBA, 0xBE}, // Mach-O file header
	}

	signatureNames := []string{"PE", "ELF", "Mach-O"}

	for i, signature := range executableSignatures {
		if bytes.HasPrefix(data, signature) {
			v.logger.Warn("Detected executable file signature at file beginning", map[string]interface{}{
				"signature_type": signatureNames[i],
				"signature_hex":  fmt.Sprintf("%x", signature),
			})
			return true
		}
	}

	// Check if it's a compressed file (ZIP/GZIP) - also only at file beginning
	compressionSignatures := [][]byte{
		{0x50, 0x4B, 0x03, 0x04}, // ZIP file header
		{0x1F, 0x8B, 0x08},       // GZIP file header
	}

	compressionNames := []string{"ZIP", "GZIP"}

	for i, signature := range compressionSignatures {
		if bytes.HasPrefix(data, signature) {
			v.logger.Warn("Detected compressed file signature at file beginning", map[string]interface{}{
				"signature_type": compressionNames[i],
				"signature_hex":  fmt.Sprintf("%x", signature),
			})
			return true
		}
	}

	// Check for script content in SVG
	dataStr := string(data)
	if strings.Contains(strings.ToLower(dataStr), "<svg") {
		return v.checkSVGScripts(dataStr)
	}

	v.logger.Info("Full security check passed")
	return false
}

// checkSVGScripts checks for script content in SVG files
func (v *ImageSecurityValidator) checkSVGScripts(dataStr string) bool {
	suspiciousStrings := []string{
		"<script",
		"javascript:",
		"vbscript:",
		"onload=",
		"onerror=",
		"eval(",
		"document.cookie",
		"window.location",
		"<iframe",
		"<object",
		"<embed",
	}

	dataStrLower := strings.ToLower(dataStr)
	for _, suspicious := range suspiciousStrings {
		if strings.Contains(dataStrLower, suspicious) {
			v.logger.Warn("Detected suspicious script content in SVG", map[string]interface{}{
				"suspicious_content": suspicious,
			})
			return true
		}
	}

	return false
}

// validateImageDecoding validates image decoding
func (v *ImageSecurityValidator) validateImageDecoding(
	data []byte,
	format string,
) ValidationResult {
	result := ValidationResult{Format: format}
	reader := bytes.NewReader(data)

	// Validate using standard library decoding
	config, actualFormat, err := image.DecodeConfig(reader)
	if err != nil {
		result.Error = fmt.Errorf("Image decoding failed: %v", err)
		result.SecurityRisk = "May contain malicious payload or corrupted image data"
		return result
	}

	// Update actual format
	if actualFormat != "" {
		result.Format = actualFormat
	}

	// Check size limits
	if config.Width > v.config.MaxWidth || config.Height > v.config.MaxHeight {
		result.Error = fmt.Errorf("Image dimension limit exceeded: %dx%d, maximum allowed: %dx%d",
			config.Width, config.Height, v.config.MaxWidth, v.config.MaxHeight)
		result.SecurityRisk = "Image too large, may consume excessive resources"
		return result
	}

	// Check total pixels
	totalPixels := int64(config.Width) * int64(config.Height)
	if totalPixels > v.config.MaxPixels {
		result.Error = fmt.Errorf("Total pixels limit exceeded: %d, maximum allowed: %d", totalPixels, v.config.MaxPixels)
		result.SecurityRisk = "Too many pixels, may lead to memory exhaustion"
		return result
	}

	// Validation successful
	result.IsValid = true
	result.Width = config.Width
	result.Height = config.Height
	result.FileSize = int64(len(data))

	v.logger.Debug("Image validation successful %v", map[string]interface{}{
		"format": result.Format,
		"width":  result.Width,
		"height": result.Height,
		"size":   result.FileSize,
	})

	return result
}

// min helper function: returns the smaller of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
