package utils

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/hajimehoshi/go-mp3"
	opus "github.com/qrtc/opus-go"
)

// OpusDecoder Wraps opus decoder
type OpusDecoder struct {
	decoder   *opus.OpusDecoder
	mu        sync.Mutex
	config    *OpusDecoderConfig
	outBuffer []byte
}

// OpusDecoderConfig Decoder configuration
type OpusDecoderConfig struct {
	SampleRate  int
	MaxChannels int
}

// NewOpusDecoder Creates a new opus decoder
func NewOpusDecoder(config *OpusDecoderConfig) (*OpusDecoder, error) {
	if config == nil {
		config = &OpusDecoderConfig{
			SampleRate:  24000, // Default to 24kHz sample rate
			MaxChannels: 1,     // Default to mono
		}
	}

	libConfig := &opus.OpusDecoderConfig{
		SampleRate:  config.SampleRate,
		MaxChannels: config.MaxChannels,
	}

	decoder, err := opus.CreateOpusDecoder(libConfig)
	if err != nil {
		return nil, fmt.Errorf("Failed to create Opus decoder: %v", err)
	}

	bufSize := config.SampleRate * 2 * config.MaxChannels * 120 / 1000
	if bufSize < 8192 {
		bufSize = 8192 // At least 8KB buffer
	}

	return &OpusDecoder{
		decoder:   decoder,
		config:    config,
		outBuffer: make([]byte, bufSize),
	}, nil
}

// Decode Decodes opus data to PCM
func (d *OpusDecoder) Decode(opusData []byte) ([]byte, error) {
	if len(opusData) == 0 {
		return nil, nil
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	// Use pre-allocated buffer
	n, err := d.decoder.Decode(opusData, d.outBuffer)
	if err != nil {
		return nil, fmt.Errorf("Opus decoding failed: %v", err)
	}

	// Return a copy of decoded PCM data
	result := make([]byte, n)
	copy(result, d.outBuffer[:n])
	return result, nil
}

// Close Closes the decoder
func (d *OpusDecoder) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.decoder != nil {
		if err := d.decoder.Close(); err != nil {
			return fmt.Errorf("Failed to close Opus decoder: %v", err)
		}
		d.decoder = nil
	}
	return nil
}

func MP3ToPCMData(audioFile string) ([][]byte, error) {
	file, err := os.Open(audioFile)
	if err != nil {
		return nil, fmt.Errorf("Failed to open audio file: %v", err)
	}
	defer file.Close()

	decoder, err := mp3.NewDecoder(file)
	if err != nil {
		return nil, fmt.Errorf("Failed to create MP3 decoder: %v", err)
	}

	mp3SampleRate := decoder.SampleRate()

	// Check if sample rate is supported
	supportedRates := map[int]bool{8000: true, 12000: true, 16000: true, 24000: true, 48000: true}
	if !supportedRates[mp3SampleRate] {
		return nil, fmt.Errorf("MP3 sample rate %dHz is not directly supported by Opus, requires resampling", mp3SampleRate)
	}

	// decoder.Length() returns total bytes of decoded PCM data (16-bit little-endian stereo)
	pcmBytes := make([]byte, decoder.Length())
	// ReadFull ensures all requested bytes are read, otherwise returns error
	if _, err := io.ReadFull(decoder, pcmBytes); err != nil {
		// If decoder.Length() is 0, pcmBytes is empty, ReadFull reads 0 bytes, returns nil error, this is normal.
		// If decoder.Length() > 0 and ReadFull returns error, indicates incomplete PCM data read.
		return nil, fmt.Errorf("Failed to read PCM data: %v", err)
	}

	// go-mp3 decodes to 16-bit little-endian stereo PCM.
	// pcmBytes contains interleaved stereo data (LRLRLR...).
	// Each stereo sample pair (left 16-bit, right 16-bit) takes 4 bytes.
	// numMonoSamples is the number of 16-bit mono samples after conversion.
	numMonoSamples := len(pcmBytes) / 4

	if numMonoSamples == 0 {
		// Handle case where pcmBytes is empty or insufficient to form a mono sample (less than 4 bytes).
		return [][]byte{}, nil // Return empty data
	}

	pcmMonoInt16 := make([]int16, numMonoSamples)
	for i := 0; i < numMonoSamples; i++ {
		// Extract 16-bit little-endian left and right channel samples from pcmBytes
		// pcmBytes[i*4+0] = left channel low byte, pcmBytes[i*4+1] = left channel high byte
		// pcmBytes[i*4+2] = right channel low byte, pcmBytes[i*4+3] = right channel high byte
		leftSample := int16(uint16(pcmBytes[i*4+0]) | (uint16(pcmBytes[i*4+1]) << 8))
		rightSample := int16(uint16(pcmBytes[i*4+2]) | (uint16(pcmBytes[i*4+3]) << 8))

		// Mix to mono sample by averaging
		// Use int32 for intermediate sum to prevent overflow before division
		pcmMonoInt16[i] = int16((int32(leftSample) + int32(rightSample)) / 2)
	}

	// Convert []int16 type mono PCM data to []byte (still 16-bit little-endian)
	monoPcmDataBytes := make([]byte, numMonoSamples*2) // Each int16 sample takes 2 bytes
	for i, sample := range pcmMonoInt16 {
		monoPcmDataBytes[i*2] = byte(sample)        // Low byte (LSB)
		monoPcmDataBytes[i*2+1] = byte(sample >> 8) // High byte (MSB)
	}

	// Function signature requires returning [][]byte.
	// Return entire mono PCM data as a single segment/slice within the outer slice.
	return [][]byte{monoPcmDataBytes}, nil
}

func SaveAudioToWavFile(
	data []byte,
	fileName string,
	sampleRate int,
	channels int,
	bitsPerSample int,
	append bool, // New parameter: whether to append write, defaults to false
) (string, error) {
	// Process filename
	if fileName == "" {
		fileName = "output.wav"
	}

	var file *os.File
	var err error
	var currentDataSize int64 = 0

	// Check if file exists
	_, err = os.Stat(fileName)
	fileExists := !os.IsNotExist(err)

	if append && fileExists {
		// Append mode: open existing file
		file, err = os.OpenFile(fileName, os.O_RDWR, 0644)
		if err != nil {
			return "", fmt.Errorf("Failed to open file: %v", err)
		}
		defer file.Close()

		// Get current data size
		fileInfo, err := file.Stat()
		if err != nil {
			return "", fmt.Errorf("Failed to get file info: %v", err)
		}
		currentDataSize = fileInfo.Size() - 44 // Subtract WAV header size (44 bytes)
		if currentDataSize < 0 {
			currentDataSize = 0
		}

		// Seek to end of file to append data
		_, err = file.Seek(0, io.SeekEnd)
		if err != nil {
			return "", fmt.Errorf("Failed to seek to end of file: %v", err)
		}
	} else {
		// Overwrite mode: delete existing file (if exists) and create new file
		if fileExists {
			if err := os.Remove(fileName); err != nil {
				return "", fmt.Errorf("Failed to delete existing file: %v", err)
			}
		}

		// Create new file
		file, err = os.Create(fileName)
		if err != nil {
			return "", fmt.Errorf("Failed to create file: %v", err)
		}
		defer file.Close()

		// Write WAV file header
		if err := writeWavHeader(file, 0, sampleRate, channels, bitsPerSample); err != nil {
			return "", fmt.Errorf("Failed to write WAV header: %v", err)
		}
	}

	// Open existing file for appending
	file, err = os.OpenFile(fileName, os.O_WRONLY, 0o644)
	// Write audio data
	_, err = file.Write(data)
	if err != nil {
		return "", fmt.Errorf("Failed to write data: %v", err)
	}

	// Update data size in WAV header
	newDataSize := currentDataSize + int64(len(data))
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return "", fmt.Errorf("Failed to seek to start of file: %v", err)
	}

	if err := writeWavHeader(file, int(newDataSize), sampleRate, channels, bitsPerSample); err != nil {
		return "", fmt.Errorf("Failed to update WAV header: %v", err)
	}

	return fileName, nil
}

// Write WAV file header
func writeWavHeader(file *os.File, dataSize int, sampleRate, channels, bitsPerSample int) error {
	// RIFF chunk
	header := make([]byte, 44)
	copy(header[0:4], []byte("RIFF"))

	// Total file length = data size + header size(36) - 8
	fileSize := uint32(dataSize + 36)
	header[4] = byte(fileSize)
	header[5] = byte(fileSize >> 8)
	header[6] = byte(fileSize >> 16)
	header[7] = byte(fileSize >> 24)

	// File type
	copy(header[8:12], []byte("WAVE"))

	// Format chunk
	copy(header[12:16], []byte("fmt "))

	// Format chunk size (16 bytes)
	header[16] = 16
	header[17] = 0
	header[18] = 0
	header[19] = 0

	// Audio format (1 indicates PCM)
	header[20] = 1
	header[21] = 0

	// Number of channels
	header[22] = byte(channels)
	header[23] = 0

	// Sample rate
	header[24] = byte(sampleRate)
	header[25] = byte(sampleRate >> 8)
	header[26] = byte(sampleRate >> 16)
	header[27] = byte(sampleRate >> 24)

	// Byte rate = sample rate × channels × bit depth/8
	byteRate := uint32(sampleRate * channels * bitsPerSample / 8)
	header[28] = byte(byteRate)
	header[29] = byte(byteRate >> 8)
	header[30] = byte(byteRate >> 16)
	header[31] = byte(byteRate >> 24)

	// Block align = channels × bit depth/8
	blockAlign := uint16(channels * bitsPerSample / 8)
	header[32] = byte(blockAlign)
	header[33] = byte(blockAlign >> 8)

	// Bit depth
	header[34] = byte(bitsPerSample)
	header[35] = byte(bitsPerSample >> 8)

	// Data chunk
	copy(header[36:40], []byte("data"))

	// Data size
	header[40] = byte(dataSize)
	header[41] = byte(dataSize >> 8)
	header[42] = byte(dataSize >> 16)
	header[43] = byte(dataSize >> 24)

	_, err := file.Write(header)
	return err
}

// Keep original function but use new function
func SaveAudioToFile(data []byte, fileName string) (string, error) {
	// Default to 16kHz, mono, 16-bit
	return SaveAudioToWavFile(data, fileName, 24000, 1, 16, false)
}

func ReadPCMDataFromWavFile(filePath string) ([]byte, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("Failed to open WAV file: %v", err)
	}
	defer file.Close()

	// Skip WAV header
	header := make([]byte, 44)
	if _, err := file.Read(header); err != nil {
		return nil, fmt.Errorf("Failed to read WAV header: %v", err)
	}

	// Read PCM data
	pcmData, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("Failed to read PCM data: %v", err)
	}

	return pcmData, nil
}

func AudioToPCMData(audioFile string) ([][]byte, float64, error) {
	file, err := os.Open(audioFile)
	if err != nil {
		return nil, 0, fmt.Errorf("Failed to open audio file: %v", err)
	}
	defer file.Close()

	decoder, err := mp3.NewDecoder(file)
	if err != nil {
		return nil, 0, fmt.Errorf("Failed to create MP3 decoder: %v", err)
	}

	mp3SampleRate := decoder.SampleRate()
	// fmt.Println("AudioToPCMData original MP3 sample rate:", mp3SampleRate)
	// Set target sample rate to 24kHz
	targetSampleRate := 24000

	// decoder.Length() returns total bytes of decoded PCM data (16-bit little-endian stereo)
	pcmBytes := make([]byte, decoder.Length())
	// ReadFull ensures all requested bytes are read, otherwise returns error
	if _, err := io.ReadFull(decoder, pcmBytes); err != nil {
		// If decoder.Length() is 0, pcmBytes is empty, ReadFull reads 0 bytes, returns nil error, this is normal.
		// If decoder.Length() > 0 and ReadFull returns error, indicates incomplete PCM data read.
		return nil, 0, fmt.Errorf("Failed to read PCM data: %v", err)
	}

	// go-mp3 decodes to 16-bit little-endian stereo PCM.
	// pcmBytes contains interleaved stereo data (LRLRLR...).
	// Each stereo sample pair (left 16-bit, right 16-bit) takes 4 bytes.
	// numMonoSamples is the number of 16-bit mono samples after conversion.
	numMonoSamples := len(pcmBytes) / 4

	if numMonoSamples == 0 {
		// Handle case where pcmBytes is empty or insufficient to form a mono sample (less than 4 bytes).
		return [][]byte{}, 0, nil // Return empty data
	}

	pcmMonoInt16 := make([]int16, numMonoSamples)
	for i := 0; i < numMonoSamples; i++ {
		// Extract 16-bit little-endian left and right channel samples from pcmBytes
		// pcmBytes[i*4+0] = left channel low byte, pcmBytes[i*4+1] = left channel high byte
		// pcmBytes[i*4+2] = right channel low byte, pcmBytes[i*4+3] = right channel high byte
		leftSample := int16(uint16(pcmBytes[i*4+0]) | (uint16(pcmBytes[i*4+1]) << 8))
		rightSample := int16(uint16(pcmBytes[i*4+2]) | (uint16(pcmBytes[i*4+3]) << 8))

		// Mix to mono sample by averaging
		// Use int32 for intermediate sum to prevent overflow before division
		pcmMonoInt16[i] = int16((int32(leftSample) + int32(rightSample)) / 2)
	}

	// Resample to target sample rate (if needed)
	var resampledPcmInt16 []int16
	var finalSampleRate int

	if mp3SampleRate != targetSampleRate {
		fmt.Printf("Resampling from %dHz to %dHz\n", mp3SampleRate, targetSampleRate)
		resampledPcmInt16 = resamplePCM(pcmMonoInt16, mp3SampleRate, targetSampleRate)
		finalSampleRate = targetSampleRate
	} else {
		resampledPcmInt16 = pcmMonoInt16
		finalSampleRate = mp3SampleRate
	}

	// Convert []int16 type mono PCM data to []byte (still 16-bit little-endian)
	monoPcmDataBytes := make([]byte, len(resampledPcmInt16)*2) // Each int16 sample takes 2 bytes
	for i, sample := range resampledPcmInt16 {
		monoPcmDataBytes[i*2] = byte(sample)        // Low byte (LSB)
		monoPcmDataBytes[i*2+1] = byte(sample >> 8) // High byte (MSB)
	}

	// Audio playback duration (based on resampled data)
	duration := float64(len(resampledPcmInt16)) / float64(finalSampleRate) // Duration of mono PCM data (seconds)

	// Function signature requires returning [][]byte.
	// Return entire mono PCM data as a single segment/slice within the outer slice.
	return [][]byte{monoPcmDataBytes}, duration, nil
}

// AudioToOpusData converts audio file to Opus data chunks
func AudioToOpusData(audioFile string) ([][]byte, float64, error) {
	var pcmData [][]byte
	var err error
	var duration float64

	// Get sample rate (fixed use of 24000Hz as Opus encoding sample rate)
	// If sample rate is not 24000Hz, PCMSlicesToOpusData will handle resampling
	opusSampleRate := 24000
	channels := 1

	if strings.HasSuffix(audioFile, ".mp3") {
		// First convert MP3 to PCM
		pcmData, duration, err = AudioToPCMData(audioFile)
		if err != nil {
			return nil, 0, fmt.Errorf("PCM conversion failed: %v", err)
		}

		if len(pcmData) == 0 {
			return nil, 0, fmt.Errorf("PCM conversion result is empty")
		}

	} else {
		var singlePcmData []byte
		singlePcmData, _ = ReadPCMDataFromWavFile(audioFile)
		pcmData = [][]byte{singlePcmData}
	}

	// Convert PCM to Opus
	opusData, err := PCMSlicesToOpusData(pcmData, opusSampleRate, channels, 0)
	if err != nil {
		return nil, 0, fmt.Errorf("PCM to Opus conversion failed: %v", err)
	}

	return opusData, duration, nil
}

// CopyAudioFile copies audio file
func CopyAudioFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	return err
}

// SaveAudioFile saves audio data to file
func SaveAudioFile(data []byte, filename string) error {
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("Failed to create directory: %v", err)
	}

	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("Failed to create file: %v", err)
	}
	defer f.Close()

	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("Failed to write audio data: %v", err)
	}

	return nil
}

// PCMToOpusData encodes PCM data to Opus format
func PCMToOpusData(pcmData []byte, sampleRate int, channels int) ([]byte, error) {
	if len(pcmData) == 0 {
		return nil, fmt.Errorf("PCM data is empty")
	}

	// Check if sample rate is supported
	supportedRates := map[int]bool{8000: true, 12000: true, 16000: true, 24000: true, 48000: true}
	if !supportedRates[sampleRate] {
		return nil, fmt.Errorf("Sample rate %dHz is not supported by Opus, only 8000/12000/16000/24000/48000Hz supported", sampleRate)
	}

	// Ensure PCM data length is even, required for 16-bit PCM
	if len(pcmData)%2 != 0 {
		return nil, fmt.Errorf("PCM data length must be even (16-bit sampling)")
	}

	// Convert PCM bytes to int16 samples
	numSamples := len(pcmData) / 2 / channels
	pcmInt16 := make([]int16, numSamples*channels)
	for i := 0; i < numSamples*channels; i++ {
		// Read little-endian 16-bit sample
		pcmInt16[i] = int16(uint16(pcmData[i*2]) | (uint16(pcmData[i*2+1]) << 8))
	}

	// Calculate samples per frame (60ms frame)
	samplesPerFrame := (sampleRate * 60) / 1000                         // 60ms frame
	framesCount := (numSamples + samplesPerFrame - 1) / samplesPerFrame // Round up

	// Adjust sample array size based on frame size
	paddedSampleCount := framesCount * samplesPerFrame
	if paddedSampleCount > numSamples {
		// Extend sample array to frame boundary
		paddedSamples := make([]int16, paddedSampleCount*channels)
		copy(paddedSamples, pcmInt16)
		pcmInt16 = paddedSamples
	}

	// Convert int16 samples back to byte array
	adjustedPcmData := make([]byte, len(pcmInt16)*2)
	for i, sample := range pcmInt16 {
		adjustedPcmData[i*2] = byte(sample)        // Low byte
		adjustedPcmData[i*2+1] = byte(sample >> 8) // High byte
	}

	// Create Opus encoder
	encoder, err := opus.CreateOpusEncoder(&opus.OpusEncoderConfig{
		SampleRate:    sampleRate,
		MaxChannels:   channels,
		Application:   opus.AppVoIP,
		FrameDuration: opus.Framesize60Ms, // Use 60ms frame length
	})
	if err != nil {
		return nil, fmt.Errorf("Failed to create Opus encoder: %v", err)
	}
	defer encoder.Close()

	// Output buffer
	outBuf := make([]byte, 4096)

	// Encode PCM data to Opus
	n, err := encoder.Encode(adjustedPcmData, outBuf)
	if err != nil {
		return nil, fmt.Errorf("Opus encoding failed: %v", err)
	}

	// Return actually encoded data
	return outBuf[:n], nil
}

// PCMToOpusFile encodes PCM data to Opus and saves to file
func PCMToOpusFile(pcmData []byte, filename string, sampleRate int, channels int) error {
	opusData, err := PCMToOpusData(pcmData, sampleRate, channels)
	if err != nil {
		return err
	}

	return SaveAudioFile(opusData, filename)
}

// MP3ToOpusData converts MP3 file to Opus format
func MP3ToOpusData(audioFile string) ([]byte, error) {
	// First convert MP3 to PCM
	pcmDataSlices, err := MP3ToPCMData(audioFile)
	if err != nil {
		return nil, fmt.Errorf("MP3 to PCM conversion failed: %v", err)
	}

	if len(pcmDataSlices) == 0 || len(pcmDataSlices[0]) == 0 {
		return nil, fmt.Errorf("PCM data is empty after MP3 decoding")
	}

	// Open MP3 file to get sample rate
	file, err := os.Open(audioFile)
	if err != nil {
		return nil, fmt.Errorf("Failed to open MP3 file: %v", err)
	}
	defer file.Close()

	decoder, err := mp3.NewDecoder(file)
	if err != nil {
		return nil, fmt.Errorf("Failed to create MP3 decoder: %v", err)
	}

	// Get sample rate
	sampleRate := decoder.SampleRate()
	fmt.Println("MP3 sample rate:", sampleRate)

	// Ensure PCM data length is even
	pcmData := pcmDataSlices[0]
	if len(pcmData)%2 != 0 {
		return nil, fmt.Errorf("PCM data length must be even (16-bit sampling)")
	}

	// Convert PCM bytes to int16 samples
	numSamples := len(pcmData) / 2 // Mono channel
	pcmInt16 := make([]int16, numSamples)
	for i := 0; i < numSamples; i++ {
		// Read little-endian 16-bit sample
		pcmInt16[i] = int16(uint16(pcmData[i*2]) | (uint16(pcmData[i*2+1]) << 8))
	}

	// Calculate samples per frame (60ms frame)
	samplesPerFrame := (sampleRate * 60) / 1000                         // 60ms frame
	framesCount := (numSamples + samplesPerFrame - 1) / samplesPerFrame // Round up

	// Adjust sample array size based on frame size
	paddedSampleCount := framesCount * samplesPerFrame
	if paddedSampleCount > numSamples {
		// Extend sample array to frame boundary
		paddedSamples := make([]int16, paddedSampleCount)
		copy(paddedSamples, pcmInt16)
		pcmInt16 = paddedSamples
	}

	// Convert int16 samples back to byte array
	adjustedPcmData := make([]byte, len(pcmInt16)*2)
	for i, sample := range pcmInt16 {
		adjustedPcmData[i*2] = byte(sample)        // Low byte
		adjustedPcmData[i*2+1] = byte(sample >> 8) // High byte
	}

	// Create Opus encoder
	encoder, err := opus.CreateOpusEncoder(&opus.OpusEncoderConfig{
		SampleRate:    sampleRate,
		MaxChannels:   1, // Mono
		Application:   opus.AppVoIP,
		FrameDuration: opus.Framesize60Ms, // Use 60ms frame length
	})
	if err != nil {
		return nil, fmt.Errorf("Failed to create Opus encoder: %v", err)
	}
	defer encoder.Close()

	// Output buffer
	outBuf := make([]byte, 4096)

	// Encode PCM data to Opus
	n, err := encoder.Encode(adjustedPcmData, outBuf)
	if err != nil {
		return nil, fmt.Errorf("Opus encoding failed: %v", err)
	}

	// Return actually encoded data
	return outBuf[:n], nil
}

// MP3ToOpusFile converts MP3 file to Opus and saves to file
func MP3ToOpusFile(inputFile, outputFile string, bitrate int) error {
	opusData, err := MP3ToOpusData(inputFile)
	if err != nil {
		return err
	}

	return SaveAudioFile(opusData, outputFile)
}

// PCMSlicesToOpusData encodes PCM data slices to Opus format in batch
func PCMSlicesToOpusData(pcmSlices [][]byte, sampleRate int, channels int, bitrate int) ([][]byte, error) {
	if len(pcmSlices) == 0 {
		return nil, fmt.Errorf("PCM data slices are empty")
	}

	// Check if sample rate is supported
	supportedRates := map[int]bool{8000: true, 12000: true, 16000: true, 24000: true, 48000: true}
	if !supportedRates[sampleRate] {
		return nil, fmt.Errorf("Sample rate %dHz is not supported by Opus, only 8000/12000/16000/24000/48000Hz supported", sampleRate)
	}

	// Create Opus encoder
	encoder, err := opus.CreateOpusEncoder(&opus.OpusEncoderConfig{
		SampleRate:    sampleRate,
		MaxChannels:   channels,
		Application:   opus.AppVoIP,
		FrameDuration: opus.Framesize60Ms, // Use 60ms frame length
	})
	if err != nil {
		return nil, fmt.Errorf("Failed to create Opus encoder: %v", err)
	}
	defer encoder.Close()

	// All encoded Opus data packets
	var allOpusPackets [][]byte

	// Calculate samples per frame (60ms frame)
	samplesPerFrame := (sampleRate * 60) / 1000 // 60ms frame
	// Bytes per sample (16-bit = 2 bytes)
	bytesPerSample := 2 * channels
	// Bytes per frame
	bytesPerFrame := samplesPerFrame * bytesPerSample

	for _, pcmSlice := range pcmSlices {
		if len(pcmSlice) == 0 {
			continue
		}

		// Ensure PCM data length is even
		if len(pcmSlice)%2 != 0 {
			pcmSlice = pcmSlice[:len(pcmSlice)-1] // Truncate last byte
			if len(pcmSlice) == 0 {
				continue
			}
		}

		// Calculate how many frames this PCM slice can be divided into
		numFrames := len(pcmSlice) / bytesPerFrame
		if len(pcmSlice)%bytesPerFrame != 0 {
			numFrames++ // Add one more frame if there's remaining data
		}

		// Process PCM data frame by frame
		for frameIdx := 0; frameIdx < numFrames; frameIdx++ {
			frameStart := frameIdx * bytesPerFrame
			frameEnd := frameStart + bytesPerFrame

			// Ensure not out of bounds
			if frameEnd > len(pcmSlice) {
				frameEnd = len(pcmSlice)
			}

			// Current frame's PCM data
			framePcm := pcmSlice[frameStart:frameEnd]

			// If last frame data is insufficient, need to pad with silence to full frame size
			if len(framePcm) < bytesPerFrame {
				paddedFrame := make([]byte, bytesPerFrame)
				copy(paddedFrame, framePcm)
				framePcm = paddedFrame
			}

			// Allocate output buffer (Opus encoded data is usually smaller than PCM)
			outBuf := make([]byte, len(framePcm))

			// Encode this frame's PCM data to Opus
			n, err := encoder.Encode(framePcm, outBuf)
			if err != nil {
				continue // Skip this frame, continue with next frame
			}

			if n == 0 {
				continue // Skip empty frame
			}

			// Add encoded Opus data to result set
			allOpusPackets = append(allOpusPackets, outBuf[:n])
		}
	}

	if len(allOpusPackets) == 0 {
		return nil, fmt.Errorf("All PCM slices are empty after encoding")
	}

	return allOpusPackets, nil
}

// resamplePCM resamples PCM data using linear interpolation
func resamplePCM(input []int16, inputSampleRate, outputSampleRate int) []int16 {
	if inputSampleRate == outputSampleRate {
		return input
	}

	inputLength := len(input)
	if inputLength == 0 {
		return []int16{}
	}

	// Calculate resampling ratio
	ratio := float64(inputSampleRate) / float64(outputSampleRate)
	outputLength := int(float64(inputLength) / ratio)

	if outputLength == 0 {
		return []int16{}
	}

	output := make([]int16, outputLength)

	for i := 0; i < outputLength; i++ {
		// Calculate position in input array
		srcIndex := float64(i) * ratio

		// Get integer and fractional parts
		index := int(srcIndex)
		fraction := srcIndex - float64(index)

		if index >= inputLength-1 {
			// If out of bounds, use last sample
			output[i] = input[inputLength-1]
		} else {
			// Linear interpolation
			sample1 := float64(input[index])
			sample2 := float64(input[index+1])
			interpolated := sample1 + fraction*(sample2-sample1)
			output[i] = int16(interpolated)
		}
	}

	return output
}
