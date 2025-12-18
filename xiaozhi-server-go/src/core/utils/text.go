package utils

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	// Precompiled regular expressions
	reSplitString          = regexp.MustCompile(`[.,!?;。！？；：]+`)
	reMarkdownChars        = regexp.MustCompile(`(\*\*|__|\*|_|#{1,6}\s|` + "`" + `{1,3}|~~|>\s|\[.*?\]\(.*?\)|\!\[.*?\]\(.*?\)|\|.*?\|)`)
	reRemoveAllPunctuation = regexp.MustCompile(
		`[.,!?;:，。！？、；：""''「」『』（）\(\)【】\[\]{}《》〈〉—–\-_~·…‖\|\\/*&\^%\$#@\+=<>]`,
	)
	reURL = regexp.MustCompile(`https?://[^\s]+`)
	// Match Markdown-style links: [label](https://example.com)
	reMarkdownLink        = regexp.MustCompile(`\[[^\]]+\]\(https?://[^\s)]+\)`)
	reWakeUpWord          = regexp.MustCompile(`^你好.+`)
	reRemoveParenthesesCN = regexp.MustCompile(`（[^）]*）`)   // Chinese parentheses
	reRemoveParenthesesEN = regexp.MustCompile(`\([^)]*\)`) // English parentheses
)

// splitAtLastPunctuation splits text at the last punctuation mark, optimized for chat scenarios
func SplitAtLastPunctuation(text string) (string, int) {
	if len(text) == 0 {
		return "", 0
	}

	// Define punctuation priorities for sentence segmentation
	// Priority 1: Strong pause punctuation (period, question mark, exclamation mark, etc.)
	strongPunctuations := []string{"。", "？", "！", "；", "?", "!", ";"}

	// Priority 2: Medium pause punctuation (comma, colon, etc.)
	mediumPunctuations := []string{"，", "：", ",", ".", ":"}

	// Priority 3: Light pause punctuation (enumeration comma, parentheses, etc.)
	lightPunctuations := []string{"、", "）", ")", "】", "]", "》", ">", "`", "'"}

	// Dynamically adjust minimum sentence length to avoid exceeding text length
	minLength := 2
	if len(text) < minLength {
		minLength = 1
	}

	// First look for strong pause punctuation
	if segment, pos := findLastPunctuationWithMinLength(text, strongPunctuations, minLength); pos > 0 {
		return segment, pos
	}

	// If text is longer (over 50 characters), consider medium pause punctuation
	if len(text) > 50 {
		minLength = 8
		if len(text) < minLength {
			minLength = len(text) / 2
		}
		if segment, pos := findLastPunctuationWithMinLength(text, mediumPunctuations, minLength); pos > 0 {
			return segment, pos
		}
	}

	// If text is very long (over 80 characters), consider light pause punctuation
	if len(text) > 80 {
		minLength = 8
		if len(text) < minLength {
			minLength = len(text) / 2
		}
		if segment, pos := findLastPunctuationWithMinLength(text, lightPunctuations, minLength); pos > 0 {
			return segment, pos
		}
	}

	// If no suitable punctuation found and text is too long (over 100 characters), force split at space
	if len(text) > 100 {
		minLength = 8
		if len(text) < minLength {
			minLength = len(text) / 2
		}
		if segment, pos := findLastSpaceWithMinLength(text, minLength); pos > 0 {
			return segment, pos
		}
	}

	// If text is too long (over 120 characters), force split
	if len(text) > 120 {
		cutPos := 80
		if len(text) < cutPos {
			cutPos = len(text) / 2
		}
		return text[:cutPos], cutPos
	}

	return "", 0
}

// findLastPunctuationWithMinLength finds the last punctuation position, ensuring minimum length
func findLastPunctuationWithMinLength(text string, punctuations []string, minLength int) (string, int) {
	// Safety check: ensure minLength doesn't exceed text length
	if minLength >= len(text) {
		minLength = len(text) - 1
		if minLength < 0 {
			return "", 0
		}
	}

	lastIndex := -1
	foundPunctuation := ""

	for _, punct := range punctuations {
		// Start searching from minimum length position
		searchText := text[minLength:]
		if idx := strings.LastIndex(searchText, punct); idx != -1 {
			actualIdx := idx + minLength

			// If it's a decimal point (English period) with ASCII digits on both sides, skip it
			if punct == "." {
				// Ensure indices are in range before checking (safely decode runes)
				if actualIdx > 0 && actualIdx < len(text) {
					// Decode previous rune
					beforeRune, _ := utf8.DecodeLastRuneInString(text[:actualIdx])
					// Decode next rune (starting from actualIdx+len(punct))
					afterStart := actualIdx + len(punct)
					if afterStart < len(text) {
						afterRune, _ := utf8.DecodeRuneInString(text[afterStart:])
						// Only consider it a decimal point if both sides are ASCII digits
						if beforeRune >= '0' && beforeRune <= '9' && afterRune >= '0' && afterRune <= '9' {
							continue
						}
					}
				}
			}

			if actualIdx > lastIndex {
				lastIndex = actualIdx
				foundPunctuation = punct
			}
		}
	}

	if lastIndex == -1 {
		return "", 0
	}

	endPos := lastIndex + len(foundPunctuation)

	// Check if there are quotes or parentheses after punctuation that need to be kept together
	endPos = adjustForClosingQuotes(text, endPos)

	// Ensure not exceeding text length
	if endPos > len(text) {
		endPos = len(text)
	}
	return text[:endPos], endPos
}

// adjustForClosingQuotes adjusts end position to ensure paired quotes and parentheses are kept together
func adjustForClosingQuotes(text string, pos int) int {
	if pos >= len(text) {
		return pos
	}

	// Convert to rune slice to properly handle UTF-8 characters
	runes := []rune(text)

	// Convert byte index pos to rune index
	runePos := len([]rune(text[:pos]))

	// Only handle Chinese closing quotes
	chineseClosingQuotes := map[rune]bool{
		'”': true, // Chinese right double quote
		'’': true, // Chinese right double quote
	}

	// Look ahead at most 2 characters (only consider adjacent quotes)
	maxLookAhead := 2

	for i := 0; i < maxLookAhead && runePos < len(runes); i++ {
		char := runes[runePos]

		// If it's a Chinese closing quote, include it
		if chineseClosingQuotes[char] {
			runePos++
			continue
		}

		// Stop searching if encountering other characters (including spaces, English quotes, opening quotes, etc.)
		break
	}

	// Convert rune index back to byte index and return
	return len(string(runes[:runePos]))
}

// findLastSpaceWithMinLength finds the last space position, ensuring minimum length
func findLastSpaceWithMinLength(text string, minLength int) (string, int) {
	// Safety check: ensure minLength doesn't exceed text length
	if minLength >= len(text) {
		minLength = len(text) - 1
		if minLength < 0 {
			return "", 0
		}
	}

	// Start searching for space from minimum length position
	searchText := text[minLength:]
	if idx := strings.LastIndex(searchText, " "); idx != -1 {
		actualIdx := idx + minLength
		return text[:actualIdx], actualIdx
	}
	return "", 0
}

func SplitByPunctuation(text string) []string {
	// Use regular expression to split text
	parts := reSplitString.Split(text, -1)

	// Filter out empty strings
	var result []string
	for _, part := range parts {
		if strings.TrimSpace(part) != "" {
			result = append(result, part)
		}
	}

	return result
}

func RemoveMarkdownSyntax(text string) string {
	// Replace Markdown symbols with spaces
	cleaned := reMarkdownChars.ReplaceAllString(text, "")

	return cleaned
}

// RemoveAllPunctuation removes all punctuation
func RemoveAllPunctuation(text string) string {
	// Replace punctuation with empty string
	cleaned := reRemoveAllPunctuation.ReplaceAllString(text, "")
	return cleaned
}

// RemoveURLs strips out HTTP/HTTPS URLs (including Markdown links) to avoid spelling them out in TTS
func RemoveURLs(text string) string {
	// First, handle complete Markdown links like [Label](https://example.com) → "Label"
	cleaned := reMarkdownLink.ReplaceAllStringFunc(text, func(m string) string {
		// Extract the label between the first '[' and the first ']'
		start := strings.Index(m, "[")
		end := strings.Index(m, "]")
		if start == -1 || end == -1 || end <= start+1 {
			return ""
		}
		return m[start+1 : end]
	})

	// Then remove any remaining bare URLs
	cleaned = reURL.ReplaceAllString(cleaned, "")
	// Collapse duplicated whitespace that may be left after URL removal
	return strings.TrimSpace(strings.Join(strings.Fields(cleaned), " "))
}

// extract_json_from_string extracts JSON portion from string
func Extract_json_from_string(input string) map[string]interface{} {
	// Extract outermost {}
	start := strings.Index(input, "{")
	if start == -1 {
		fmt.Println("No JSON opening symbol found")
		return nil
	}
	bracketCount := 0
	end := -1
outer:
	for i := start; i < len(input); i++ {
		switch input[i] {
		case '{':
			bracketCount++
		case '}':
			bracketCount--
			if bracketCount == 0 {
				end = i
				break outer
			}
		}
	}
	if end == -1 {
		fmt.Println("No complete JSON structure found")
		return nil
	}
	jsonStr := input[start : end+1]
	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &jsonData); err != nil {
		fmt.Println("JSON parsing error:", err)
		return nil
	}
	return jsonData
}

// joinStrings joins string slice
func JoinStrings(strs []string) string {
	var result string
	for _, s := range strs {
		result += s
	}
	return result
}

// IsWakeUpWord checks if it's a wake-up word, format "你好xx"
func IsWakeUpWord(text string) bool {
	// Check if it matches
	return reWakeUpWord.MatchString(text)
}

// IsInArray checks if text is in string array
func IsInArray(text string, array []string) bool {
	for _, item := range array {
		if item == text {
			return true
		}
	}
	return false
}

// RandomSelectFromArray randomly selects one from string array and returns it
func RandomSelectFromArray(array []string) string {
	if len(array) == 0 {
		return "Here"
	}

	// Generate random index
	index := rand.Intn(len(array))

	return array[index]
}

func GenerateSecurePassword(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()-_=+[]{}|;:,.<>?/~`"
	password := make([]byte, length)
	for i := range password {
		password[i] = charset[rand.Intn(len(charset))]
	}
	return string(password)
}

// RemoveParentheses removes parentheses and their contents
// Supports Chinese parentheses（）and English parentheses()
func RemoveParentheses(text string) string {
	// Remove Chinese parentheses and their contents
	text = reRemoveParenthesesCN.ReplaceAllString(text, "")
	// Remove English parentheses and their contents
	text = reRemoveParenthesesEN.ReplaceAllString(text, "")
	return text
}
