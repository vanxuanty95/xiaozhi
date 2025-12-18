package calendar

import (
	"context"
	"fmt"
	"os"
	"strings"

	"golang.org/x/oauth2"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

// Client wraps Google Calendar API access using an OAuth2 refresh token.
type Client struct {
	refreshToken string
}

func NewClient(credentials map[string]interface{}) (*Client, error) {
	if credentials == nil {
		return nil, fmt.Errorf("missing credentials")
	}
	rt, _ := credentials["refresh_token"].(string)
	rt = strings.TrimSpace(rt)
	if rt == "" {
		return nil, fmt.Errorf("missing refresh_token in credentials")
	}
	return &Client{refreshToken: rt}, nil
}

func (c *Client) ListPrimaryEvents(ctx context.Context, timeMinRFC3339 string, timeMaxRFC3339 string, limit int64) ([]*calendar.Event, error) {
	clientID := os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET")
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(clientSecret) == "" {
		return nil, fmt.Errorf("missing GOOGLE_OAUTH_CLIENT_ID / GOOGLE_OAUTH_CLIENT_SECRET for Google Calendar access")
	}
	if strings.TrimSpace(c.refreshToken) == "" {
		return nil, fmt.Errorf("missing refresh_token for Google Calendar access")
	}
	if strings.TrimSpace(timeMinRFC3339) == "" || strings.TrimSpace(timeMaxRFC3339) == "" {
		return nil, fmt.Errorf("missing time range")
	}
	if limit <= 0 {
		limit = 10
	}

	cfg := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scopes: []string{
			"https://www.googleapis.com/auth/calendar.readonly",
		},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.google.com/o/oauth2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
		},
	}

	ts := cfg.TokenSource(ctx, &oauth2.Token{RefreshToken: c.refreshToken})
	httpClient := oauth2.NewClient(ctx, ts)

	svc, err := calendar.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Google Calendar API client: %w", err)
	}

	events, err := svc.Events.
		List("primary").
		TimeMin(timeMinRFC3339).
		TimeMax(timeMaxRFC3339).
		SingleEvents(true).
		OrderBy("startTime").
		MaxResults(limit).
		Do()
	if err != nil {
		return nil, err
	}

	return events.Items, nil
}

// CreatePrimaryEvent creates an event in the user's primary calendar.
// If allDay is true, startDate/endDate must be YYYY-MM-DD and endDate is exclusive per Google Calendar API.
// If allDay is false, startDateTime/endDateTime must be RFC3339.
func (c *Client) CreatePrimaryEvent(
	ctx context.Context,
	title string,
	location string,
	allDay bool,
	startDate string,
	endDate string,
	startDateTime string,
	endDateTime string,
) (*calendar.Event, error) {
	clientID := os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET")
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(clientSecret) == "" {
		return nil, fmt.Errorf("missing GOOGLE_OAUTH_CLIENT_ID / GOOGLE_OAUTH_CLIENT_SECRET for Google Calendar access")
	}
	if strings.TrimSpace(c.refreshToken) == "" {
		return nil, fmt.Errorf("missing refresh_token for Google Calendar access")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, fmt.Errorf("missing title")
	}

	cfg := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scopes: []string{
			"https://www.googleapis.com/auth/calendar.events",
		},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.google.com/o/oauth2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
		},
	}

	ts := cfg.TokenSource(ctx, &oauth2.Token{RefreshToken: c.refreshToken})
	httpClient := oauth2.NewClient(ctx, ts)

	svc, err := calendar.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create Google Calendar API client: %w", err)
	}

	ev := &calendar.Event{
		Summary: title,
	}
	if strings.TrimSpace(location) != "" {
		ev.Location = strings.TrimSpace(location)
	}

	if allDay {
		startDate = strings.TrimSpace(startDate)
		endDate = strings.TrimSpace(endDate)
		if startDate == "" || endDate == "" {
			return nil, fmt.Errorf("missing start/end date for all-day event")
		}
		ev.Start = &calendar.EventDateTime{Date: startDate}
		ev.End = &calendar.EventDateTime{Date: endDate}
	} else {
		startDateTime = strings.TrimSpace(startDateTime)
		endDateTime = strings.TrimSpace(endDateTime)
		if startDateTime == "" || endDateTime == "" {
			return nil, fmt.Errorf("missing start/end datetime for timed event")
		}
		ev.Start = &calendar.EventDateTime{DateTime: startDateTime}
		ev.End = &calendar.EventDateTime{DateTime: endDateTime}
	}

	created, err := svc.Events.Insert("primary", ev).Do()
	if err != nil {
		return nil, err
	}
	return created, nil
}
