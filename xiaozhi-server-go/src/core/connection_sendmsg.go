package core

import (
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"
	"xiaozhi-server-go/src/core/utils"
)

var outboundMCPID uint64 = 1000

func nextOutboundMCPID() uint64 {
	return atomic.AddUint64(&outboundMCPID, 1)
}

// sendHelloMessage sends welcome message
func (h *ConnectionHandler) sendHelloMessage() error {
	// Add safety checks
	if h.conn == nil {
		return fmt.Errorf("connection object not initialized, cannot send hello message")
	}

	// Other possible nil checks
	if h.config == nil {
		return fmt.Errorf("configuration object not initialized")
	}

	hello := make(map[string]interface{})
	hello["type"] = "hello"
	hello["version"] = 1
	hello["transport"] = "websocket"
	hello["session_id"] = h.sessionID
	hello["audio_params"] = map[string]interface{}{
		"format":         h.serverAudioFormat,
		"sample_rate":    h.serverAudioSampleRate,
		"channels":       h.serverAudioChannels,
		"frame_duration": h.serverAudioFrameDuration,
	}
	data, err := json.Marshal(hello)
	if err != nil {
		return fmt.Errorf("failed to serialize welcome message: %v", err)
	}

	return h.conn.WriteMessage(1, data)
}

func (h *ConnectionHandler) sendTTSMessage(state string, text string, textIndex int) error {
	// Send TTS status end notification
	stateMsg := map[string]interface{}{
		"type":        "tts",
		"state":       state,
		"session_id":  h.sessionID,
		"text":        text,
		"index":       textIndex,
		"audio_codec": "opus", // Indicates using Opus encoding
	}
	data, err := json.Marshal(stateMsg)
	if err != nil {
		return fmt.Errorf("failed to serialize %s status: %v", state, err)
	}
	if err := h.conn.WriteMessage(1, data); err != nil {
		return fmt.Errorf("failed to send %s status: %v", state, err)
	}
	return nil
}

func (h *ConnectionHandler) sendSTTMessage(text string) error {
	sttMsg := map[string]interface{}{
		"type":       "stt",
		"text":       text,
		"session_id": h.sessionID,
	}
	jsonData, err := json.Marshal(sttMsg)
	if err != nil {
		return fmt.Errorf("failed to serialize STT message: %v", err)
	}
	if err := h.conn.WriteMessage(1, jsonData); err != nil {
		return fmt.Errorf("failed to send STT message: %v", err)
	}

	return nil
}

// sendEmotionMessage sends emotion message
func (h *ConnectionHandler) sendEmotionMessage(emotion string) error {
	data := map[string]interface{}{
		"type":       "llm",
		"text":       utils.GetEmotionEmoji(emotion),
		"emotion":    emotion,
		"session_id": h.sessionID,
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to serialize emotion message: %v", err)
	}
	return h.conn.WriteMessage(1, jsonData)
}

// sendStreamURLMessage sends a message that instructs the device to stream audio from a URL.
// This is used for YouTube-backed music playback where the server does not proxy the audio.
func (h *ConnectionHandler) sendStreamURLMessage(audioURL string, title string, textIndex int, round int) {
	if audioURL == "" {
		return
	}
	// For now we send a simple JSON payload; device can extend its client to handle this type.
	msg := map[string]interface{}{
		"type":       "stream_audio",
		"session_id": h.sessionID,
		"index":      textIndex,
		"round":      round,
		"audio_url":  audioURL,
		"title":      title,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		h.LogError(fmt.Sprintf("Failed to serialize stream_audio message: %v", err))
		return
	}
	if err := h.conn.WriteMessage(1, data); err != nil {
		h.LogError(fmt.Sprintf("Failed to send stream_audio message: %v", err))
	}
}

// sendMCPToolCallMessage asks the device to call a local MCP tool (e.g. self.music.play_song).
// This matches the firmware behavior where music playback is initiated via MCP and the device
// then fetches metadata from /stream_pcm and MP3 bytes from audio_url.
func (h *ConnectionHandler) sendMCPToolCallMessage(toolName string, arguments map[string]any) {
	if toolName == "" {
		return
	}
	id := nextOutboundMCPID()
	msg := map[string]any{
		"type":       "mcp",
		"session_id": h.sessionID,
		"payload": map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"method":  "tools/call",
			"params": map[string]any{
				"name":      toolName,
				"arguments": arguments,
			},
		},
	}
	data, err := json.Marshal(msg)
	if err != nil {
		h.LogError(fmt.Sprintf("Failed to serialize mcp tool call message: %v", err))
		return
	}
	if err := h.conn.WriteMessage(1, data); err != nil {
		h.LogError(fmt.Sprintf("Failed to send mcp tool call message: %v", err))
	}
}

func (h *ConnectionHandler) sendAudioMessage(filepath string, text string, textIndex int, round int) {
	startTime := time.Now() // Record send task start time
	defer func() {
		// After audio is sent, decide whether to delete file based on configuration
		h.deleteAudioFileIfNeeded(filepath, "Audio sending completed")

		spentTime := time.Since(startTime).Milliseconds()
		h.LogDebug(fmt.Sprintf("[TTS] [Send task %d/%dms/%dms] %s", textIndex, h.tts_last_text_index, spentTime, text))
		h.providers.asr.ResetStartListenTime()
		if textIndex == h.tts_last_text_index {
			if round != h.talkRound {
				h.LogInfo("sendTTSMessage stop: Skipping end status send, round has changed")
			} else {
				h.sendTTSMessage("stop", "", textIndex)
				if h.closeAfterChat {
					h.Close()
				} else {
					h.clearSpeakStatus()
				}
			}
		}
	}()

	if len(filepath) == 0 {
		return
	}
	// Check round
	if round != h.talkRound {
		h.LogInfo(fmt.Sprintf("sendAudioMessage: Skipping audio from expired round: task round=%d, current round=%d, text=%s",
			round, h.talkRound, text))
		// Even if skipping, delete audio file based on configuration
		h.deleteAudioFileIfNeeded(filepath, "Skipping expired round")
		return
	}

	if atomic.LoadInt32(&h.serverVoiceStop) == 1 { // Server voice stopped
		h.LogInfo(fmt.Sprintf("sendAudioMessage server voice stopped, no longer sending audio data: %s", text))
		// Also delete audio file based on configuration when server voice is stopped
		h.deleteAudioFileIfNeeded(filepath, "Server voice stopped")
		return
	}

	var audioData [][]byte
	var duration float64
	var err error

	// Use TTS provider's method to convert audio to Opus format
	if h.serverAudioFormat == "pcm" {
		h.LogInfo("Server audio format is PCM, sending directly")
		audioData, duration, err = utils.AudioToPCMData(filepath)
		if err != nil {
			h.LogError(fmt.Sprintf("Audio to PCM conversion failed: %v", err))
			return
		}
	} else if h.serverAudioFormat == "opus" {
		audioData, duration, err = utils.AudioToOpusData(filepath)
		if err != nil {
			h.LogError(fmt.Sprintf("Audio to Opus conversion failed: %v", err))
			return
		}
	}

	// Send TTS status start notification
	if err := h.sendTTSMessage("sentence_start", text, textIndex); err != nil {
		h.LogError(fmt.Sprintf("Failed to send TTS start status: %v", err))
		return
	}

	if textIndex == 1 {
		now := time.Now()
		spentTime := now.Sub(h.roundStartTime)
		h.logger.Debug("First sentence response time %s First sentence [%s], round: %d", spentTime, text, round)
	}
	h.logger.Debug("TTS sending(%s): \"%s\" (index:%d/%d, duration:%f, frames:%d)", h.serverAudioFormat, text, textIndex, h.tts_last_text_index, duration, len(audioData))

	// Send audio data in time-sliced manner
	if err := h.sendAudioFrames(audioData, text, round); err != nil {
		h.LogError(fmt.Sprintf("Failed to send audio data in time-sliced manner: %v", err))
		return
	}

	// Send TTS status end notification
	if err := h.sendTTSMessage("sentence_end", text, textIndex); err != nil {
		h.LogError(fmt.Sprintf("Failed to send TTS end status: %v", err))
		return
	}
}

// sendAudioFrames sends audio frames in time-sliced manner to avoid overflowing client buffer
func (h *ConnectionHandler) sendAudioFrames(audioData [][]byte, text string, round int) error {
	if len(audioData) == 0 {
		return nil
	}

	startTime := time.Now()
	playPosition := 0 // Play position (milliseconds)

	// Pre-buffering: Send first few frames to improve playback smoothness
	preBufferFrames := 3
	if len(audioData) < preBufferFrames {
		preBufferFrames = len(audioData)
	}
	preBufferTime := time.Duration(h.serverAudioFrameDuration*preBufferFrames) * time.Millisecond // Pre-buffer time (milliseconds)

	// Send pre-buffer frames
	for i := 0; i < preBufferFrames; i++ {
		// Check if interrupted
		if atomic.LoadInt32(&h.serverVoiceStop) == 1 || round != h.talkRound {
			h.LogInfo(fmt.Sprintf("Audio sending interrupted (pre-buffer stage): frame=%d/%d, text=%s", i+1, preBufferFrames, text))
			return nil
		}

		if err := h.conn.WriteMessage(2, audioData[i]); err != nil {
			return fmt.Errorf("failed to send pre-buffer audio frame: %v", err)
		}
		playPosition += h.serverAudioFrameDuration
	}

	// Send remaining audio frames
	remainingFrames := audioData[preBufferFrames:]
	for i, chunk := range remainingFrames {
		// Check if interrupted or round changed
		if atomic.LoadInt32(&h.serverVoiceStop) == 1 || round != h.talkRound {
			h.LogInfo(fmt.Sprintf("Audio sending interrupted: frame=%d/%d, text=%s", i+preBufferFrames+1, len(audioData), text))
			return nil
		}

		// Check if connection is closed
		select {
		case <-h.stopChan:
			return nil
		default:
		}

		// Calculate expected send time
		expectedTime := startTime.Add(time.Duration(playPosition)*time.Millisecond - preBufferTime)
		currentTime := time.Now()
		delay := expectedTime.Sub(currentTime)

		// Flow control delay handling
		if delay > 0 {
			// Use simple interruptible sleep
			ticker := time.NewTicker(10 * time.Millisecond) // Fixed 10ms check interval
			defer ticker.Stop()

			endTime := time.Now().Add(delay)
			for time.Now().Before(endTime) {
				select {
				case <-ticker.C:
					// Check interrupt conditions
					if atomic.LoadInt32(&h.serverVoiceStop) == 1 || round != h.talkRound {
						h.LogInfo(fmt.Sprintf("Audio sending interrupted during delay: frame=%d/%d, text=%s", i+preBufferFrames+1, len(audioData), text))
						return nil
					}
				case <-h.stopChan:
					return nil
				}
			}
		}

		// Send audio frame
		if err := h.conn.WriteMessage(2, chunk); err != nil {
			return fmt.Errorf("failed to send audio frame: %v", err)
		}

		playPosition += h.serverAudioFrameDuration
	}
	time.Sleep(preBufferTime) // Ensure pre-buffer time has passed
	spentTime := time.Since(startTime).Milliseconds()
	h.LogInfo(fmt.Sprintf("[TTS] [Audio frames %d/%dms/%dms] %s", len(audioData), playPosition, spentTime, text))
	return nil
}
