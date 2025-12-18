package tts

import (
	"fmt"
	"os"
	"path/filepath"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/core/providers"
	"xiaozhi-server-go/src/core/utils"
)

// Config TTS configuration structure
type Config struct {
	Name            string              `yaml:"name"` // TTS provider name
	Type            string              `yaml:"type"`
	OutputDir       string              `yaml:"output_dir"`
	Voice           string              `yaml:"voice,omitempty"`
	Rate            string              `yaml:"rate,omitempty"` // Speech rate (provider-specific). For Edge: "+20%" / "-10%"
	Format          string              `yaml:"format,omitempty"`
	SampleRate      int                 `yaml:"sample_rate,omitempty"`
	AppID           string              `yaml:"appid"`
	Token           string              `yaml:"token"`
	Cluster         string              `yaml:"cluster"`
	SupportedVoices []configs.VoiceInfo `yaml:"supported_voices"` // Supported voice list
}

// Provider TTS provider interface
type Provider interface {
	providers.TTSProvider
}

// BaseProvider TTS base implementation
type BaseProvider struct {
	config     *Config
	deleteFile bool
}

// Config Gets configuration
func (p *BaseProvider) Config() *Config {
	return p.config
}

// DeleteFile Gets whether to delete file flag
func (p *BaseProvider) DeleteFile() bool {
	return p.deleteFile
}

// NewBaseProvider Creates TTS base provider
func NewBaseProvider(config *Config, deleteFile bool) *BaseProvider {
	return &BaseProvider{
		config:     config,
		deleteFile: deleteFile,
	}
}

// Initialize Initializes provider
func (p *BaseProvider) Initialize() error {
	if err := os.MkdirAll(p.config.OutputDir, 0o755); err != nil {
		return fmt.Errorf("Failed to create output directory: %v", err)
	}
	return nil
}

func IsSupportedVoice(voice string, supportedVoices []configs.VoiceInfo) (bool, string, error) {
	if voice == "" {
		return false, "", fmt.Errorf("Voice cannot be empty")
	}
	cnNames := map[string]string{}
	enNames := map[string]string{}
	voiceNames := []string{}
	for _, v := range supportedVoices {
		cnNames[v.DisplayName] = v.Name // Chinese name
		enNames[v.Name] = v.Name        // English name (actually voice name)
		voiceNames = append(voiceNames, v.Name)
	}

	// If it's Chinese name, convert to voice name
	if enVoice, ok := cnNames[voice]; ok {
		voice = enVoice
	}

	// If it's English name, convert to voice name
	if enVoice, ok := enNames[voice]; ok {
		voice = enVoice
	}

	// Check if voice is in supported list
	if !utils.IsInArray(voice, voiceNames) {
		return false, "", fmt.Errorf("Unsupported voice: %s, available voices: %v", voice, voiceNames)
	}

	return true, voice, nil
}

func (p *BaseProvider) SetVoice(voice string) (error, string) {
	isSupported, newVoice, err := IsSupportedVoice(voice, p.config.SupportedVoices)
	if err != nil {
		return err, ""
	}
	if !isSupported {
		return fmt.Errorf("Unsupported voice: %s", voice), ""
	}
	p.Config().Voice = newVoice
	return nil, newVoice
}

// Cleanup cleans up resources
func (p *BaseProvider) Cleanup() error {
	if p.deleteFile {
		// Clean temporary files in output directory
		pattern := filepath.Join(p.config.OutputDir, "*.{wav,mp3,opus}")
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return fmt.Errorf("Failed to find temporary files: %v", err)
		}
		for _, file := range matches {
			if err := os.Remove(file); err != nil {
				return fmt.Errorf("Failed to delete temporary file: %v", err)
			}
		}
	}
	return nil
}

// Factory TTS factory function type
type Factory func(config *Config, deleteFile bool) (Provider, error)

var factories = make(map[string]Factory)

// Register registers TTS provider factory
func Register(name string, factory Factory) {
	factories[name] = factory
}

// Create creates TTS provider instance
func Create(name string, config *Config, deleteFile bool) (Provider, error) {
	factory, ok := factories[name]
	if !ok {
		return nil, fmt.Errorf("Unknown TTS provider: %s", name)
	}

	provider, err := factory(config, deleteFile)
	if err != nil {
		return nil, fmt.Errorf("Failed to create TTS provider: %v", err)
	}

	if err := provider.Initialize(); err != nil {
		return nil, fmt.Errorf("Failed to initialize TTS provider: %v", err)
	}

	return provider, nil
}
