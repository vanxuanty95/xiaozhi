package utils

import (
	"strings"
	"time"
)

// GetCountryFromLanguage extracts country code from language string and returns full country name
// Examples: "en_us" -> "United States", "vi_vn" -> "Vietnam", "zh-CN" -> "China"
func GetCountryFromLanguage(language string) string {
	if language == "" {
		return ""
	}

	// Parse language code: format is usually "lang_country" (e.g., "en_us", "vi_vn", "zh_cn")
	parts := strings.Split(strings.ToLower(language), "_")
	if len(parts) < 2 {
		parts = strings.Split(strings.ToLower(language), "-")
		if len(parts) < 2 {
			return ""
		}
	}

	countryCode := strings.ToLower(parts[len(parts)-1])

	// Map country codes to full country names for TTS
	countryNameMap := map[string]string{
		// North America
		"us": "United States",
		"ca": "Canada",
		"mx": "Mexico",
		// Asia
		"cn": "China",
		"tw": "Taiwan",
		"hk": "Hong Kong",
		"sg": "Singapore",
		"my": "Malaysia",
		"ph": "Philippines",
		"vn": "Vietnam",
		"th": "Thailand",
		"id": "Indonesia",
		"kh": "Cambodia",
		"la": "Laos",
		"jp": "Japan",
		"kr": "South Korea",
		"in": "India",
		"pk": "Pakistan",
		"bd": "Bangladesh",
		// Europe
		"gb": "United Kingdom",
		"uk": "United Kingdom",
		"de": "Germany",
		"fr": "France",
		"it": "Italy",
		"es": "Spain",
		"ru": "Russia",
		// Oceania
		"au": "Australia",
		"nz": "New Zealand",
		// South America
		"br": "Brazil",
		"ar": "Argentina",
		"cl": "Chile",
		// Middle East
		"ae": "United Arab Emirates",
		"sa": "Saudi Arabia",
		"tr": "Turkey",
		"il": "Israel",
	}

	if countryName, exists := countryNameMap[countryCode]; exists {
		return countryName
	}

	// Country code not found in map, return empty string
	return ""
}

// GetTimezoneOffsetFromLanguage extracts country code from language (e.g., "en_us" -> "us", "vi_vn" -> "vn")
// and returns timezone offset in minutes
func GetTimezoneOffsetFromLanguage(language string) int {
	if language == "" {
		// Default to server's timezone if no language specified
		_, offset := time.Now().Zone()
		return offset / 60
	}

	// Parse language code: format is usually "lang_country" (e.g., "en_us", "vi_vn", "zh_cn")
	parts := strings.Split(strings.ToLower(language), "_")
	if len(parts) < 2 {
		parts = strings.Split(strings.ToLower(language), "-")
		if len(parts) < 2 {
			// No country code found, use server's timezone
			_, offset := time.Now().Zone()
			return offset / 60
		}
	}

	countryCode := parts[len(parts)-1] // Get last part as country code

	// Map country codes to timezone offsets (UTC offset in minutes)
	// Common timezones for major countries/regions
	timezoneMap := map[string]int{
		// North America
		"us": -300, // UTC-5 (EST) - most common US timezone
		"ca": -300, // UTC-5 (EST) - Eastern Canada
		"mx": -360, // UTC-6 (CST) - Mexico
		// Asia
		"cn": 480, // UTC+8 (CST) - China
		"tw": 480, // UTC+8 - Taiwan
		"hk": 480, // UTC+8 - Hong Kong
		"sg": 480, // UTC+8 - Singapore
		"my": 480, // UTC+8 - Malaysia
		"ph": 480, // UTC+8 - Philippines
		"vn": 420, // UTC+7 - Vietnam
		"th": 420, // UTC+7 - Thailand
		"id": 420, // UTC+7 - Indonesia (Western)
		"kh": 420, // UTC+7 - Cambodia
		"la": 420, // UTC+7 - Laos
		"jp": 540, // UTC+9 - Japan
		"kr": 540, // UTC+9 - South Korea
		"in": 330, // UTC+5:30 - India
		"pk": 300, // UTC+5 - Pakistan
		"bd": 360, // UTC+6 - Bangladesh
		// Europe
		"gb": 0,   // UTC+0 (GMT) - United Kingdom
		"uk": 0,   // UTC+0 (GMT) - United Kingdom (alternative)
		"de": 60,  // UTC+1 (CET) - Germany
		"fr": 60,  // UTC+1 (CET) - France
		"it": 60,  // UTC+1 (CET) - Italy
		"es": 60,  // UTC+1 (CET) - Spain
		"ru": 180, // UTC+3 (Moscow) - Russia
		// Oceania
		"au": 600, // UTC+10 (AEST) - Australia (Eastern)
		"nz": 780, // UTC+13 (NZDT) - New Zealand
		// South America
		"br": -180, // UTC-3 (BRT) - Brazil
		"ar": -180, // UTC-3 - Argentina
		"cl": -180, // UTC-3 - Chile
		// Middle East
		"ae": 240, // UTC+4 - UAE
		"sa": 180, // UTC+3 - Saudi Arabia
		"tr": 180, // UTC+3 - Turkey
		"il": 120, // UTC+2 - Israel
	}

	if offset, exists := timezoneMap[countryCode]; exists {
		return offset
	}

	// Country code not found in map, use server's timezone as fallback
	_, offset := time.Now().Zone()
	return offset / 60
}
