package types

type AudioChunk struct {
	Text      string // Associated text content
	Index     int    // Text index, used to mark text order in this round
	Round     int    // Round number, used to mark dialogue round
	Data      []byte // Audio data
	Timestamp int64  // Timestamp, used to mark data block order
	EOF       bool   // Whether this is the last data block
	Encoding  string // Audio encoding format, e.g. "mp3", "wav"
}
