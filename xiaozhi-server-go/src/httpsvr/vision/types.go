package vision

// VisionRequest Vision analysis request structure (parsed from multipart form)
// @Description Vision analysis request body
// @Param question formData string true "Question text"
// @Param image formData file true "Image file"
// @Param Device-Id header string true "Device ID"
// @Param Client-Id header string false "Client ID"
// @Param image_path formData string false "Image path"
type VisionRequest struct {
	Question  string // Question text (obtained from form field)
	Image     []byte // Image data (obtained from file field)
	DeviceID  string // Device ID (obtained from request header)
	ClientID  string // Client ID (obtained from request header)
	ImagePath string // Image path
}

// VisionResponse Vision standard response structure (compatible with Python version)
// @Description Vision analysis response body
// @Success 200 {object} VisionResponse
// @Failure 400 {object} VisionResponse
// @Failure 401 {object} VisionResponse
// @Failure 500 {object} VisionResponse
type VisionResponse struct {
	Success bool   `json:"success"`           // Whether successful
	Result  string `json:"result,omitempty"`  // Analysis result (on success)
	Message string `json:"message,omitempty"` // Error message (on failure)
}

// VisionStatusResponse Vision status response structure
// @Description Vision status response body
type VisionStatusResponse struct {
	Message string // Status information (plain text)
}

// AuthVerifyResult authentication verification result
type AuthVerifyResult struct {
	IsValid  bool
	DeviceID string
}
