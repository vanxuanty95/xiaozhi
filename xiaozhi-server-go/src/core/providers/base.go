package providers

import (
	"context"
	"xiaozhi-server-go/src/core/types"
)

// Provider Base interface for all providers
type Provider interface {
	Initialize() error
	Cleanup() error
}

type AsrEventListener interface {
	OnAsrResult(result string, isFinalResult bool) bool
}

// ASRProvider Speech recognition provider interface
type ASRProvider interface {
	Provider
	// Directly recognize audio data
	Transcribe(ctx context.Context, audioData []byte) (string, error)
	// Add audio data to buffer
	AddAudio(data []byte) error

	// Send the last audio chunk and mark as finished
	SendLastAudio(data []byte) error

	SetListener(listener AsrEventListener)

	// Set user preferences, such as language
	SetUserPreferences(preferences map[string]interface{}) error

	// Reset ASR state
	Reset() error

	// Disconnect long-lived ASR connection
	CloseConnection() error

	// Get current silence count
	GetSilenceCount() int

	ResetSilenceCount()

	ResetStartListenTime()

	EnableSilenceDetection(bEnable bool)
}

// TTSProvider Text-to-speech provider interface
type TTSProvider interface {
	Provider

	// Synthesize audio and return file path
	ToTTS(text string) (string, error)

	SetVoice(voice string) (error, string)
}

// LLMProvider Large Language Model provider interface
type LLMProvider interface {
	types.LLMProvider
}

// Message Dialogue message
type Message = types.Message
