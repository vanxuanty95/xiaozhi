package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	cal "xiaozhi-mcp-server/pkg/calendar"

	"github.com/mark3labs/mcp-go/mcp"
	"google.golang.org/api/googleapi"
)

// AddScheduleHandler creates Google Calendar events using a draft+confirm flow.
type AddScheduleHandler struct{}

func NewAddScheduleHandler() *AddScheduleHandler { return &AddScheduleHandler{} }

func (h *AddScheduleHandler) Name() string { return "add_schedule" }

func (h *AddScheduleHandler) Description() string {
	return "Create a Calendar event. Uses a draft+confirm flow: first call returns a draft preview; call again with confirm=true to create. Title is required. If no time is provided, event is all-day."
}

func (h *AddScheduleHandler) InputSchema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"title": map[string]interface{}{
				"type":        "string",
				"description": "Event title (required)",
			},
			"when": map[string]interface{}{
				"type":        "string",
				"description": "Date specification: relative like 'today', 'tomorrow', or full date like '21 12 2025', '21-12-2025', '21/12/2025'. If omitted and day not provided, defaults to today.",
			},
			"day": map[string]interface{}{
				"type":        "number",
				"description": "Day of month (1-31) for phrases like 'on 29'. Uses the current month/year based on server time and timezone.",
			},
			"start_time": map[string]interface{}{
				"type":        "string",
				"description": "Optional start time (e.g., '15:00', '3pm', '3:30pm'). If omitted, event is all-day.",
			},
			"end_time": map[string]interface{}{
				"type":        "string",
				"description": "Optional end time. If omitted but start_time is present, defaults to +60 minutes.",
			},
			"location": map[string]interface{}{
				"type":        "string",
				"description": "Optional location",
			},
			"confirm": map[string]interface{}{
				"type":        "boolean",
				"description": "Set true to create the event. Default false (draft only).",
			},
		},
		Required: []string{"title"},
	}
}

func (h *AddScheduleHandler) Handle(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Printf("[Handler] 🗓️  AddScheduleHandler: Starting add schedule")

	credentials, _ := args["_credentials"].(map[string]interface{})
	delete(args, "_credentials")

	// Injected by core server for correctness.
	serverNowUTCStr, _ := args["_server_now_utc_rfc3339"].(string)
	delete(args, "_server_now_utc_rfc3339")

	tzOffsetMinutes := 0
	tzProvided := false
	if v, ok := args["_timezone_offset_minutes"]; ok {
		switch t := v.(type) {
		case float64:
			tzOffsetMinutes = int(t)
			tzProvided = true
		case int:
			tzOffsetMinutes = t
			tzProvided = true
		case int64:
			tzOffsetMinutes = int(t)
			tzProvided = true
		}
	}
	delete(args, "_timezone_offset_minutes")

	title, _ := args["title"].(string)
	title = strings.TrimSpace(title)
	if title == "" {
		return mcp.NewToolResultError("Missing required parameter: title"), nil
	}

	when, _ := args["when"].(string)
	startTimeStr, _ := args["start_time"].(string)
	endTimeStr, _ := args["end_time"].(string)
	location, _ := args["location"].(string)
	confirm := false
	if v, ok := args["confirm"].(bool); ok {
		confirm = v
	}

	day := 0
	if v, ok := args["day"].(float64); ok {
		day = int(v)
	} else if v, ok := args["day"].(int); ok {
		day = v
	}

	if credentials == nil {
		return mcp.NewToolResultText("Google is not connected. Please connect Google OAuth2 in the User page first."), nil
	}

	loc := time.Local
	if tzProvided {
		loc = time.FixedZone("user", tzOffsetMinutes*60)
	}

	serverNow := time.Now().UTC()
	if strings.TrimSpace(serverNowUTCStr) != "" {
		if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(serverNowUTCStr)); err == nil {
			serverNow = parsed.UTC()
		}
	}
	nowLocal := serverNow.In(loc)

	// Resolve date (local) from 'day' or 'when'.
	log.Printf("[Handler] 🗓️  AddScheduleHandler: Resolving date - when=%q, day=%d, nowLocal=%s", when, day, nowLocal.Format("2006-01-02 15:04:05"))
	eventDate, label, err := resolveTargetDate(nowLocal, when, day)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Invalid date: %v", err)), nil
	}
	log.Printf("[Handler] 🗓️  AddScheduleHandler: Resolved date - eventDate=%s, label=%q", eventDate.Format("2006-01-02"), label)

	startTimeStr = strings.TrimSpace(startTimeStr)
	endTimeStr = strings.TrimSpace(endTimeStr)
	allDay := startTimeStr == ""

	if allDay && endTimeStr != "" {
		return mcp.NewToolResultError("end_time provided without start_time"), nil
	}

	var startDT time.Time
	var endDT time.Time
	if !allDay {
		hh, mm, err := parseClock(startTimeStr)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Invalid start_time: %v", err)), nil
		}
		startDT = time.Date(eventDate.Year(), eventDate.Month(), eventDate.Day(), hh, mm, 0, 0, loc)

		if endTimeStr != "" {
			ehh, emm, err := parseClock(endTimeStr)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Invalid end_time: %v", err)), nil
			}
			endDT = time.Date(eventDate.Year(), eventDate.Month(), eventDate.Day(), ehh, emm, 0, 0, loc)
			if !endDT.After(startDT) {
				return mcp.NewToolResultError("end_time must be after start_time"), nil
			}
		} else {
			// Default duration: 60 minutes
			endDT = startDT.Add(60 * time.Minute)
		}
	}

	// Build draft preview text
	draftText := buildDraftText(label, eventDate, allDay, startDT, endDT, title, location)
	if !confirm {
		// Draft only
		return mcp.NewToolResultText(draftText + "\n\nSay confirm/yes/okay to create it."), nil
	}

	client, err := cal.NewClient(credentials)
	if err != nil {
		// Do not log credentials; log the reason (e.g., missing refresh_token) for debugging.
		log.Printf("[Handler] ❌ AddScheduleHandler: Failed to create calendar client: %v", err)
		return mcp.NewToolResultText("Google is not connected. Please connect Google OAuth2 in the User page first."), nil
	}

	if allDay {
		startDate := eventDate.Format("2006-01-02")
		endDate := eventDate.AddDate(0, 0, 1).Format("2006-01-02") // exclusive
		_, err = client.CreatePrimaryEvent(ctx, title, location, true, startDate, endDate, "", "")
	} else {
		_, err = client.CreatePrimaryEvent(ctx, title, location, false, "", "", startDT.UTC().Format(time.RFC3339), endDT.UTC().Format(time.RFC3339))
	}
	if err != nil {
		var gErr *googleapi.Error
		if errors.As(err, &gErr) {
			if gErr.Code == 401 || gErr.Code == 403 {
				return mcp.NewToolResultText("Google Calendar write access is not authorized yet. Please disconnect and reconnect Google OAuth2 in the User page to grant Calendar permission."), nil
			}
		}
		lower := strings.ToLower(err.Error())
		if strings.Contains(lower, "insufficient") && strings.Contains(lower, "scope") {
			return mcp.NewToolResultText("Google Calendar write access is not authorized yet. Please disconnect and reconnect Google OAuth2 in the User page to grant Calendar permission."), nil
		}
		if strings.Contains(lower, "invalid_grant") {
			return mcp.NewToolResultText("Google authorization has expired or been revoked. Please reconnect Google OAuth2 in the User page."), nil
		}
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create calendar event: %v", err)), nil
	}

	return mcp.NewToolResultText("Created. " + draftText), nil
}

func resolveTargetDate(nowLocal time.Time, when string, day int) (time.Time, string, error) {
	loc := nowLocal.Location()
	today := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, loc)

	// First, try to parse full date strings (e.g., "21 12 2025", "21-12-2025", "21/12/2025")
	if when != "" {
		if parsedDate, err := parseFullDate(when, loc); err == nil {
			return parsedDate, parsedDate.Format("2006-01-02"), nil
		}
	}

	// Then check relative terms
	w := strings.ToLower(strings.TrimSpace(when))
	if strings.Contains(w, "tomorrow") {
		return today.AddDate(0, 0, 1), "tomorrow", nil
	}
	if strings.Contains(w, "yesterday") {
		return today.AddDate(0, 0, -1), "yesterday", nil
	}
	if strings.Contains(w, "today") {
		return today, "today", nil
	}

	// Then try day-only logic
	if day <= 0 {
		day = extractDayFromWhen(when)
	}
	if day > 0 {
		if day < 1 || day > 31 {
			return time.Time{}, "", fmt.Errorf("day must be 1-31")
		}
		// Same month/year as nowLocal.
		d := time.Date(nowLocal.Year(), nowLocal.Month(), day, 0, 0, 0, 0, loc)
		// time.Date normalizes overflow (e.g. Feb 31), so validate.
		if d.Month() != nowLocal.Month() || d.Day() != day {
			return time.Time{}, "", fmt.Errorf("invalid day %d for %s %d", day, nowLocal.Month().String(), nowLocal.Year())
		}
		return d, fmt.Sprintf("on %s", d.Format("2006-01-02")), nil
	}

	// Fallback: treat unknown as today (keeps voice UX smooth).
	if w == "" {
		return today, "today", nil
	}
	return today, "today", nil
}

var reOnDay = regexp.MustCompile(`(?i)\bon\s*(\d{1,2})\b`)

func extractDayFromWhen(when string) int {
	m := reOnDay.FindStringSubmatch(strings.TrimSpace(when))
	if len(m) != 2 {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// parseFullDate attempts to parse full date strings in various formats:
// - "21 12 2025" (DD MM YYYY)
// - "21-12-2025" (DD-MM-YYYY)
// - "21/12/2025" (DD/MM/YYYY)
// - "2025-12-21" (YYYY-MM-DD)
// - "12/21/2025" (MM/DD/YYYY - US format)
// - "on 21 12 2025" (with prefix "on")
func parseFullDate(s string, loc *time.Location) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty date string")
	}

	// Remove common prefixes like "on", "for", "at"
	s = regexp.MustCompile(`(?i)^\s*(on|for|at)\s+`).ReplaceAllString(s, "")

	// Try YYYY-MM-DD first (ISO format)
	if t, err := time.ParseInLocation("2006-01-02", s, loc); err == nil {
		return t, nil
	}

	// Extract potential date patterns (3 numbers separated by spaces, dashes, or slashes)
	datePattern := regexp.MustCompile(`(\d{1,2})[\s\-/]+(\d{1,2})[\s\-/]+(\d{4})`)
	matches := datePattern.FindStringSubmatch(s)
	if len(matches) == 4 {
		d, err1 := strconv.Atoi(matches[1])
		m, err2 := strconv.Atoi(matches[2])
		y, err3 := strconv.Atoi(matches[3])
		if err1 == nil && err2 == nil && err3 == nil {
			// Check if it's likely DD-MM-YYYY (day > 12) or MM-DD-YYYY (month > 12)
			if d > 12 && m <= 12 {
				// DD-MM-YYYY format
				if t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, loc); t.Year() == y && t.Month() == time.Month(m) && t.Day() == d {
					return t, nil
				}
			} else if m > 12 && d <= 12 {
				// MM-DD-YYYY format (US)
				if t := time.Date(y, time.Month(d), m, 0, 0, 0, 0, loc); t.Year() == y && t.Month() == time.Month(d) && t.Day() == m {
					return t, nil
				}
			} else if d <= 31 && m <= 12 {
				// Ambiguous: try DD-MM-YYYY first (more common internationally)
				if t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, loc); t.Year() == y && t.Month() == time.Month(m) && t.Day() == d {
					return t, nil
				}
				// Fallback to MM-DD-YYYY
				if t := time.Date(y, time.Month(d), m, 0, 0, 0, 0, loc); t.Year() == y && t.Month() == time.Month(d) && t.Day() == m {
					return t, nil
				}
			}
		}
	}

	// Also try splitting by spaces/dashes/slashes (fallback for edge cases)
	parts := regexp.MustCompile(`[\s\-/]+`).Split(s, -1)
	if len(parts) == 3 {
		d, err1 := strconv.Atoi(parts[0])
		m, err2 := strconv.Atoi(parts[1])
		y, err3 := strconv.Atoi(parts[2])
		if err1 == nil && err2 == nil && err3 == nil {
			// Check if it's likely DD-MM-YYYY (day > 12) or MM-DD-YYYY (month > 12)
			if d > 12 && m <= 12 {
				// DD-MM-YYYY format
				if t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, loc); t.Year() == y && t.Month() == time.Month(m) && t.Day() == d {
					return t, nil
				}
			} else if m > 12 && d <= 12 {
				// MM-DD-YYYY format (US)
				if t := time.Date(y, time.Month(d), m, 0, 0, 0, 0, loc); t.Year() == y && t.Month() == time.Month(d) && t.Day() == m {
					return t, nil
				}
			} else if d <= 31 && m <= 12 {
				// Ambiguous: try DD-MM-YYYY first (more common internationally)
				if t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, loc); t.Year() == y && t.Month() == time.Month(m) && t.Day() == d {
					return t, nil
				}
				// Fallback to MM-DD-YYYY
				if t := time.Date(y, time.Month(d), m, 0, 0, 0, 0, loc); t.Year() == y && t.Month() == time.Month(d) && t.Day() == m {
					return t, nil
				}
			}
		}
	}

	return time.Time{}, fmt.Errorf("could not parse date: %s", s)
}

// parseClock accepts formats like: 15:04, 3pm, 3:30pm, 3 am, 03:05.
func parseClock(s string) (hour int, min int, err error) {
	raw := strings.ToLower(strings.TrimSpace(s))
	raw = strings.ReplaceAll(raw, " ", "")
	if raw == "" {
		return 0, 0, fmt.Errorf("empty time")
	}

	// 24h HH:MM
	if strings.Contains(raw, ":") && !strings.HasSuffix(raw, "am") && !strings.HasSuffix(raw, "pm") {
		parts := strings.Split(raw, ":")
		if len(parts) != 2 {
			return 0, 0, fmt.Errorf("invalid time")
		}
		h, err1 := strconv.Atoi(parts[0])
		m, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return 0, 0, fmt.Errorf("invalid time")
		}
		if h < 0 || h > 23 || m < 0 || m > 59 {
			return 0, 0, fmt.Errorf("time out of range")
		}
		return h, m, nil
	}

	// 12h with am/pm
	ampm := ""
	if strings.HasSuffix(raw, "am") {
		ampm = "am"
		raw = strings.TrimSuffix(raw, "am")
	} else if strings.HasSuffix(raw, "pm") {
		ampm = "pm"
		raw = strings.TrimSuffix(raw, "pm")
	}
	if ampm != "" {
		hh := 0
		mm := 0
		if strings.Contains(raw, ":") {
			parts := strings.Split(raw, ":")
			if len(parts) != 2 {
				return 0, 0, fmt.Errorf("invalid time")
			}
			h, err1 := strconv.Atoi(parts[0])
			m, err2 := strconv.Atoi(parts[1])
			if err1 != nil || err2 != nil {
				return 0, 0, fmt.Errorf("invalid time")
			}
			hh, mm = h, m
		} else {
			h, err := strconv.Atoi(raw)
			if err != nil {
				return 0, 0, fmt.Errorf("invalid time")
			}
			hh, mm = h, 0
		}
		if hh < 1 || hh > 12 || mm < 0 || mm > 59 {
			return 0, 0, fmt.Errorf("time out of range")
		}
		if ampm == "am" {
			if hh == 12 {
				hh = 0
			}
		} else {
			if hh != 12 {
				hh += 12
			}
		}
		return hh, mm, nil
	}

	return 0, 0, fmt.Errorf("unsupported time format")
}

func buildDraftText(label string, date time.Time, allDay bool, startDT time.Time, endDT time.Time, title string, location string) string {
	title = strings.TrimSpace(title)
	locSuffix := ""
	if strings.TrimSpace(location) != "" {
		locSuffix = fmt.Sprintf(" (%s)", strings.TrimSpace(location))
	}
	if allDay {
		return fmt.Sprintf("Draft: %s (all day) %s%s", date.Format("2006-01-02"), title, locSuffix)
	}
	return fmt.Sprintf("Draft: %s %s-%s %s%s", date.Format("2006-01-02"), startDT.Format("15:04"), endDT.Format("15:04"), title, locSuffix)
}
