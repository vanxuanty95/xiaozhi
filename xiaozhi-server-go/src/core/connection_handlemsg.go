package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"xiaozhi-server-go/src/core/chat"
	"xiaozhi-server-go/src/core/image"
	"xiaozhi-server-go/src/core/providers"
	"xiaozhi-server-go/src/core/utils"
)

// handleMessage handles received messages
func (h *ConnectionHandler) handleMessage(messageType int, message []byte) error {
	switch messageType {
	case 1: // Text message
		h.clientTextQueue <- string(message)
		return nil
	case 2: // Binary message (audio data)
		if h.clientAudioFormat == "pcm" {
			// Put PCM data directly into queue
			h.clientAudioQueue <- message
		} else if h.clientAudioFormat == "opus" {
			// Check if opus decoder is initialized
			if h.opusDecoder != nil {
				// Decode opus data to PCM
				decodedData, err := h.opusDecoder.Decode(message)
				if err != nil {
					h.logger.Error(fmt.Sprintf("Failed to decode Opus audio: %v", err))
					// Even if decoding fails, try to pass raw data to ASR for processing
					h.clientAudioQueue <- message
				} else {
					// Decoding successful, put PCM data into queue
					h.logger.Debug(fmt.Sprintf("Opus decoding successful: %d bytes -> %d bytes", len(message), len(decodedData)))
					if len(decodedData) > 0 {
						h.clientAudioQueue <- decodedData
					}
				}
			} else {
				// No decoder, pass raw data directly
				h.clientAudioQueue <- message
			}
		}
		return nil
	default:
		h.logger.Error(fmt.Sprintf("Unknown message type: %d", messageType))
		return fmt.Errorf("Unknown message type: %d", messageType)
	}
}

// processClientTextMessage handles text data
func (h *ConnectionHandler) processClientTextMessage(ctx context.Context, text string) error {
	// Parse JSON message
	var msgJSON interface{}
	if err := json.Unmarshal([]byte(text), &msgJSON); err != nil {
		return h.conn.WriteMessage(1, []byte(text))
	}

	// Check if it's a numeric type
	if _, ok := msgJSON.(float64); ok {
		return h.conn.WriteMessage(1, []byte(text))
	}

	// Parse as map type to handle specific messages
	msgMap, ok := msgJSON.(map[string]interface{})
	if !ok {
		return fmt.Errorf("Message format error")
	}

	// Dispatch handling based on message type
	msgType, ok := msgMap["type"].(string)
	if !ok {
		return fmt.Errorf("Message type error")
	}

	switch msgType {
	case "hello":
		return h.handleHelloMessage(msgMap)
	case "abort":
		return h.clientAbortChat()
	case "listen":
		return h.handleListenMessage(msgMap)
	case "iot":
		return h.handleIotMessage(msgMap)
	case "chat":
		return h.handleChatMessage(ctx, text)
	case "vision":
		return h.handleVisionMessage(msgMap)
	case "image":
		return h.handleImageMessage(ctx, msgMap)
	case "mcp":
		return h.mcpManager.HandleXiaoZhiMCPMessage(msgMap)
	default:
		h.logger.Warn("=== Unknown message type ===", map[string]interface{}{
			"unknown_type": msgType,
			"full_message": msgMap,
		})
		return fmt.Errorf("Unknown message type: %s", msgType)
	}
}

func (h *ConnectionHandler) handleVisionMessage(msgMap map[string]interface{}) error {
	// Handle vision message
	cmd := msgMap["cmd"].(string)
	if cmd == "gen_pic" {
	} else if cmd == "gen_video" {
	} else if cmd == "read_img" {
	}
	return nil
}

// handleHelloMessage handles welcome message
// Client will upload voice format, sample rate and other information
func (h *ConnectionHandler) handleHelloMessage(msgMap map[string]interface{}) error {
	h.LogInfo(fmt.Sprintf("[Client] [hello Received welcome message] %v", msgMap))
	// Get client encoding format
	if audioParams, ok := msgMap["audio_params"].(map[string]interface{}); ok {
		if format, ok := audioParams["format"].(string); ok {
			h.clientAudioFormat = format
			if format == "pcm" {
				// Client uses PCM format, server also uses PCM format
				h.serverAudioFormat = "pcm"
			}
		}
		if sampleRate, ok := audioParams["sample_rate"].(float64); ok {
			h.clientAudioSampleRate = int(sampleRate)
		}
		if channels, ok := audioParams["channels"].(float64); ok {
			h.clientAudioChannels = int(channels)
		}
		if frameDuration, ok := audioParams["frame_duration"].(float64); ok {
			h.clientAudioFrameDuration = int(frameDuration)
		}
		h.LogInfo(fmt.Sprintf("[Client] [Audio parameters %s/%d/%d/%d]",
			h.clientAudioFormat, h.clientAudioSampleRate, h.clientAudioChannels, h.clientAudioFrameDuration))
	}
	h.sendHelloMessage()
	h.closeOpusDecoder()
	// Initialize opus decoder
	opusDecoder, err := utils.NewOpusDecoder(&utils.OpusDecoderConfig{
		SampleRate:  h.clientAudioSampleRate, // Client uses 24kHz sample rate
		MaxChannels: h.clientAudioChannels,   // Mono audio
	})
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to initialize Opus decoder: %v", err))
	} else {
		h.opusDecoder = opusDecoder
		h.LogInfo("[Opus] [Decoder] Initialization successful")
	}

	return nil
}

// handleListenMessage handles voice-related messages
func (h *ConnectionHandler) handleListenMessage(msgMap map[string]interface{}) error {

	// Handle state parameter
	state, ok := msgMap["state"].(string)
	if !ok {
		return fmt.Errorf("listen message missing state parameter")
	}

	// Handle mode parameter
	if mode, ok := msgMap["mode"].(string); ok {
		h.clientListenMode = mode
		h.LogInfo(fmt.Sprintf("[Client] [Audio pickup mode %s/%s]", h.clientListenMode, state))
		h.providers.asr.SetListener(h)
	}

	switch state {
	case "start":
		if h.client_asr_text != "" && h.clientListenMode == "manual" {
			h.clientAbortChat()
		}
		h.client_asr_text = ""
	case "stop":
		h.providers.asr.SendLastAudio([]byte{}) // Send empty data to mark end
		h.LogInfo("Client stopped voice recognition")
	case "detect":
		text, hasText := msgMap["text"].(string)

		if hasText && text != "" {
			// Only text, use normal LLM processing
			h.LogInfo(fmt.Sprintf("[Detect] [Pure text message %s] Use LLM processing", text))
			return h.handleChatMessage(context.Background(), text)
		} else {
			// Neither image nor text
			h.logger.Warn("detect message has neither text nor image parameter")
			return fmt.Errorf("detect message missing text or image parameter")
		}
	}
	return nil
}

// handleIotMessage handles IOT device messages
func (h *ConnectionHandler) handleIotMessage(msgMap map[string]interface{}) error {
	if descriptors, ok := msgMap["descriptors"].([]interface{}); ok {
		// Handle device descriptors
		// Specific IOT device descriptor handling logic needs to be implemented here
		h.LogInfo(fmt.Sprintf("Received IOT device descriptors: %v", descriptors))
	}
	if states, ok := msgMap["states"].([]interface{}); ok {
		// Handle device states
		// Specific IOT device state handling logic needs to be implemented here
		h.LogInfo(fmt.Sprintf("Received IOT device states: %v", states))
	}
	return nil
}

// handleImageMessage handles image messages
func (h *ConnectionHandler) handleImageMessage(ctx context.Context, msgMap map[string]interface{}) error {
	// Increment dialogue round
	h.talkRound++
	currentRound := h.talkRound
	h.LogInfo(fmt.Sprintf("Starting new image dialogue round: %d", currentRound))

	// Check if VLLLM Provider exists
	if h.providers.vlllm == nil {
		h.logger.Warn("VLLLM service not configured, image message will be ignored")
		return h.conn.WriteMessage(1, []byte("System does not support image processing functionality"))
	}

	// Parse text content
	text, ok := msgMap["text"].(string)
	if !ok {
		text = "Please describe this image" // Default prompt
	}

	// Parse image data
	imageDataMap, ok := msgMap["image_data"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("Missing image data")
	}

	imageData := image.ImageData{}
	if url, ok := imageDataMap["url"].(string); ok {
		imageData.URL = url
	}
	if data, ok := imageDataMap["data"].(string); ok {
		imageData.Data = data
	}
	if format, ok := imageDataMap["format"].(string); ok {
		imageData.Format = format
	}

	// Validate image data
	if imageData.URL == "" && imageData.Data == "" {
		return fmt.Errorf("Image data is empty")
	}

	h.LogInfo(fmt.Sprintf("Received image message %v", map[string]interface{}{
		"text":        text,
		"has_url":     imageData.URL != "",
		"has_data":    imageData.Data != "",
		"format":      imageData.Format,
		"data_length": len(imageData.Data),
	}))

	// Send STT message immediately
	err := h.sendSTTMessage(text)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Failed to send STT message: %v", err))
		return fmt.Errorf("Failed to send STT message: %v", err)
	}

	// Send TTS start status
	if err := h.sendTTSMessage("start", "", 0); err != nil {
		h.logger.Error(fmt.Sprintf("Failed to send TTS start status: %v", err))
		return fmt.Errorf("Failed to send TTS start status: %v", err)
	}

	// Send thinking state emotion
	if err := h.sendEmotionMessage("thinking"); err != nil {
		h.logger.Error(fmt.Sprintf("Failed to send thinking state emotion message: %v", err))
		return fmt.Errorf("Failed to send emotion message: %v", err)
	}

	// Add user message to dialogue history (with image information description)
	userMessage := fmt.Sprintf("%s [User sent a %s format image]", text, imageData.Format)
	h.dialogueManager.Put(chat.Message{
		Role:    "user",
		Content: userMessage,
	})

	// Get dialogue history
	messages := make([]providers.Message, 0)
	for _, msg := range h.dialogueManager.GetLLMDialogue() {
		// Exclude the last message containing image information because we'll use VLLLM to process it
		if msg.Role == "user" && strings.Contains(msg.Content, "[User sent a") {
			continue
		}
		messages = append(messages, providers.Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	return h.genResponseByVLLM(ctx, messages, imageData, text, currentRound)
}
