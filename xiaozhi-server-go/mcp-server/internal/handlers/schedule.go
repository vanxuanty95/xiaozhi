package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	cal "xiaozhi-mcp-server/pkg/calendar"

	"github.com/mark3labs/mcp-go/mcp"
	gcal "google.golang.org/api/calendar/v3"
	"google.golang.org/api/googleapi"
)

// ScheduleHandler handles Google Calendar schedule requests.
type ScheduleHandler struct{}

func NewScheduleHandler() *ScheduleHandler { return &ScheduleHandler{} }

func (h *ScheduleHandler) Name() string { return "check_schedule" }

func (h *ScheduleHandler) Description() string {
	return "Check your calendar schedule for a relative date range (today, tomorrow, yesterday, this week, next week). Returns a short list (time, title, location)."
}

func (h *ScheduleHandler) InputSchema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"when": map[string]interface{}{
				"type":        "string",
				"description": "Relative time range like 'today', 'tomorrow', 'yesterday', 'this week', 'next week'. If omitted, defaults to 'today'.",
			},
			"limit": map[string]interface{}{
				"type":        "number",
				"description": "Maximum number of events to return (default: 10)",
			},
			"start": map[string]interface{}{
				"type":        "string",
				"description": "Optional RFC3339 start datetime (overrides 'when')",
			},
			"end": map[string]interface{}{
				"type":        "string",
				"description": "Optional RFC3339 end datetime (overrides 'when')",
			},
			"start_date": map[string]interface{}{
				"type":        "string",
				"description": "Optional start date in YYYY-MM-DD (overrides 'when')",
			},
			"end_date": map[string]interface{}{
				"type":        "string",
				"description": "Optional end date in YYYY-MM-DD (overrides 'when')",
			},
		},
		Required: []string{},
	}
}

func (h *ScheduleHandler) Handle(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Printf("[Handler] 📅 ScheduleHandler: Starting schedule lookup")

	credentials, _ := args["_credentials"].(map[string]interface{})
	delete(args, "_credentials")

	// Optional timezone offset injected by core server (minutes).
	tzProvided := false
	tzOffsetMinutes := 0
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

	when, _ := args["when"].(string)
	startStr, _ := args["start"].(string)
	endStr, _ := args["end"].(string)
	startDate, _ := args["start_date"].(string)
	endDate, _ := args["end_date"].(string)

	limit := int64(10)
	if limitVal, ok := args["limit"].(float64); ok && limitVal > 0 {
		limit = int64(limitVal)
	}

	if credentials == nil {
		return mcp.NewToolResultText("Google is not connected. Please connect Google OAuth2 in the User page first."), nil
	}

	loc := time.Local
	if tzProvided {
		loc = time.FixedZone("user", tzOffsetMinutes*60)
	}

	start, end, label, multiDay, err := buildScheduleRange(loc, when, startStr, endStr, startDate, endDate)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Invalid schedule time range: %v", err)), nil
	}

	client, err := cal.NewClient(credentials)
	if err != nil {
		return mcp.NewToolResultText("Google is not connected. Please connect Google OAuth2 in the User page first."), nil
	}

	items, err := client.ListPrimaryEvents(ctx, start.Format(time.RFC3339), end.Format(time.RFC3339), limit)
	if err != nil {
		var gErr *googleapi.Error
		if errors.As(err, &gErr) {
			// Common case after adding new scopes: user must reconnect to grant calendar scope.
			if gErr.Code == 401 || gErr.Code == 403 {
				return mcp.NewToolResultText("Google Calendar access is not authorized yet. Please disconnect and reconnect Google OAuth2 in the User page to grant Calendar permission."), nil
			}
		}
		// Also handle typical oauth2 errors that bubble up as strings.
		lower := strings.ToLower(err.Error())
		if strings.Contains(lower, "insufficient") && strings.Contains(lower, "scope") {
			return mcp.NewToolResultText("Google Calendar access is not authorized yet. Please disconnect and reconnect Google OAuth2 in the User page to grant Calendar permission."), nil
		}
		if strings.Contains(lower, "invalid_grant") {
			return mcp.NewToolResultText("Google authorization has expired or been revoked. Please reconnect Google OAuth2 in the User page."), nil
		}
		return mcp.NewToolResultError(fmt.Sprintf("Failed to read Google Calendar: %v", err)), nil
	}

	if len(items) == 0 {
		return mcp.NewToolResultText(fmt.Sprintf("No events found for %s.", label)), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d event(s) for %s:\n\n", len(items), label))
	for i, ev := range items {
		sb.WriteString(fmt.Sprintf("%d) %s\n", i+1, formatEventLine(ev, loc, multiDay)))
	}

	return mcp.NewToolResultText(sb.String()), nil
}

func buildScheduleRange(loc *time.Location, when, startStr, endStr, startDate, endDate string) (start time.Time, end time.Time, label string, multiDay bool, err error) {
	// Explicit RFC3339 start/end wins.
	if strings.TrimSpace(startStr) != "" || strings.TrimSpace(endStr) != "" {
		if strings.TrimSpace(startStr) == "" || strings.TrimSpace(endStr) == "" {
			return time.Time{}, time.Time{}, "", false, fmt.Errorf("both start and end are required when using RFC3339 overrides")
		}
		s, err1 := time.Parse(time.RFC3339, strings.TrimSpace(startStr))
		e, err2 := time.Parse(time.RFC3339, strings.TrimSpace(endStr))
		if err1 != nil || err2 != nil {
			return time.Time{}, time.Time{}, "", false, fmt.Errorf("start/end must be RFC3339")
		}
		if !e.After(s) {
			return time.Time{}, time.Time{}, "", false, fmt.Errorf("end must be after start")
		}
		s = s.In(loc)
		e = e.In(loc)
		lbl := fmt.Sprintf("%s to %s", s.Format("2006-01-02"), e.Format("2006-01-02"))
		return s, e, lbl, s.Format("2006-01-02") != e.Add(-time.Nanosecond).Format("2006-01-02"), nil
	}

	// Explicit YYYY-MM-DD date range next.
	if strings.TrimSpace(startDate) != "" || strings.TrimSpace(endDate) != "" {
		if strings.TrimSpace(startDate) == "" || strings.TrimSpace(endDate) == "" {
			return time.Time{}, time.Time{}, "", false, fmt.Errorf("both start_date and end_date are required when using date overrides")
		}
		sd, err1 := time.ParseInLocation("2006-01-02", strings.TrimSpace(startDate), loc)
		ed, err2 := time.ParseInLocation("2006-01-02", strings.TrimSpace(endDate), loc)
		if err1 != nil || err2 != nil {
			return time.Time{}, time.Time{}, "", false, fmt.Errorf("start_date/end_date must be YYYY-MM-DD")
		}
		s := beginningOfDay(sd, loc)
		e := beginningOfDay(ed, loc)
		if !e.After(s) {
			return time.Time{}, time.Time{}, "", false, fmt.Errorf("end_date must be after start_date (exclusive)")
		}
		lbl := fmt.Sprintf("%s to %s", s.Format("2006-01-02"), e.AddDate(0, 0, -1).Format("2006-01-02"))
		return s, e, lbl, s.Format("2006-01-02") != e.Add(-time.Nanosecond).Format("2006-01-02"), nil
	}

	// Relative ranges.
	w := strings.ToLower(strings.TrimSpace(when))
	if w == "" {
		w = "today"
	}

	now := time.Now().In(loc)
	today := beginningOfDay(now, loc)

	switch {
	case strings.Contains(w, "yesterday"):
		start = today.AddDate(0, 0, -1)
		end = today
		label = "yesterday"
		multiDay = false
		return
	case strings.Contains(w, "tomorrow"):
		start = today.AddDate(0, 0, 1)
		end = today.AddDate(0, 0, 2)
		label = "tomorrow"
		multiDay = false
		return
	case strings.Contains(w, "next week"):
		ws := startOfWeek(today, loc).AddDate(0, 0, 7)
		start = ws
		end = ws.AddDate(0, 0, 7)
		label = "next week"
		multiDay = true
		return
	case strings.Contains(w, "last week") || strings.Contains(w, "previous week"):
		ws := startOfWeek(today, loc).AddDate(0, 0, -7)
		start = ws
		end = ws.AddDate(0, 0, 7)
		label = "last week"
		multiDay = true
		return
	case strings.Contains(w, "this week") || (strings.Contains(w, "week") && !strings.Contains(w, "next") && !strings.Contains(w, "last") && !strings.Contains(w, "previous")):
		ws := startOfWeek(today, loc)
		start = ws
		end = ws.AddDate(0, 0, 7)
		label = "this week"
		multiDay = true
		return
	default:
		// today (fallback)
		start = today
		end = today.AddDate(0, 0, 1)
		label = "today"
		multiDay = false
		return
	}
}

func beginningOfDay(t time.Time, loc *time.Location) time.Time {
	tt := t.In(loc)
	return time.Date(tt.Year(), tt.Month(), tt.Day(), 0, 0, 0, 0, loc)
}

// startOfWeek returns Monday 00:00 for the week containing t.
func startOfWeek(t time.Time, loc *time.Location) time.Time {
	day := beginningOfDay(t, loc)
	// time.Weekday: Sunday=0 ... Saturday=6
	daysSinceMonday := (int(day.Weekday()) + 6) % 7 // Monday=0 ... Sunday=6
	return day.AddDate(0, 0, -daysSinceMonday)
}

func formatEventLine(ev *gcal.Event, loc *time.Location, multiDay bool) string {
	title := strings.TrimSpace(ev.Summary)
	if title == "" {
		title = "Untitled event"
	}

	locSuffix := ""
	if strings.TrimSpace(ev.Location) != "" {
		locSuffix = fmt.Sprintf(" (%s)", strings.TrimSpace(ev.Location))
	}

	// All-day event
	if ev.Start != nil && strings.TrimSpace(ev.Start.Date) != "" {
		d, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(ev.Start.Date), loc)
		prefix := "All day: "
		if multiDay && err == nil {
			prefix = d.Format("Mon") + " All day: "
		}
		return prefix + title + locSuffix
	}

	// Timed event
	startLabel := ""
	endLabel := ""

	if ev.Start != nil && strings.TrimSpace(ev.Start.DateTime) != "" {
		if st, err := time.Parse(time.RFC3339, strings.TrimSpace(ev.Start.DateTime)); err == nil {
			st = st.In(loc)
			if multiDay {
				startLabel = st.Format("Mon 15:04")
			} else {
				startLabel = st.Format("15:04")
			}
		}
	}
	if ev.End != nil && strings.TrimSpace(ev.End.DateTime) != "" {
		if et, err := time.Parse(time.RFC3339, strings.TrimSpace(ev.End.DateTime)); err == nil {
			et = et.In(loc)
			endLabel = et.Format("15:04")
		}
	}

	timePart := startLabel
	// Only show end time for same-day, non-multiDay responses to keep TTS short.
	if !multiDay && startLabel != "" && endLabel != "" {
		timePart = fmt.Sprintf("%s-%s", startLabel, endLabel)
	}
	if timePart == "" {
		timePart = "Time unknown"
	}

	return fmt.Sprintf("%s %s%s", timePart, title, locSuffix)
}
