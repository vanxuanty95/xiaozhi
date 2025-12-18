package email

import (
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"os"
	"strings"

	"golang.org/x/oauth2"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

func (c *Client) sendViaGmailAPI(to, subject, body string) error {
	clientID := os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return fmt.Errorf("missing GOOGLE_OAUTH_CLIENT_ID / GOOGLE_OAUTH_CLIENT_SECRET for Gmail sending")
	}
	if strings.TrimSpace(c.refreshToken) == "" {
		return fmt.Errorf("missing refresh_token for Gmail sending")
	}

	cfg := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scopes: []string{
			"https://www.googleapis.com/auth/gmail.send",
		},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.google.com/o/oauth2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
		},
	}

	ctx := context.Background()
	ts := cfg.TokenSource(ctx, &oauth2.Token{RefreshToken: c.refreshToken})
	httpClient := oauth2.NewClient(ctx, ts)

	svc, err := gmail.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return fmt.Errorf("failed to create Gmail API client: %w", err)
	}

	raw := buildRFC2822Message(to, subject, body)
	encoded := base64.RawURLEncoding.EncodeToString([]byte(raw))

	_, err = svc.Users.Messages.Send("me", &gmail.Message{Raw: encoded}).Do()
	if err != nil {
		return fmt.Errorf("gmail send failed: %w", err)
	}
	return nil
}

func buildRFC2822Message(to, subject, body string) string {
	// RFC 2822 message. Gmail will set the From based on the authorized account.
	// We must encode non-ASCII subject/body properly to avoid mojibake.
	encodedSubject := subject
	if strings.TrimSpace(subject) != "" {
		encodedSubject = mime.BEncoding.Encode("UTF-8", subject)
	}

	// Keep user-provided paragraph breaks, but normalize line endings to CRLF per RFC.
	// We deliberately avoid quoted-printable here to prevent soft-wrapping mid-sentence
	// from showing up as visible line breaks in some email clients.
	body = strings.ReplaceAll(body, "\r\n", "\n")
	body = strings.ReplaceAll(body, "\n", "\r\n")

	lines := []string{
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s", encodedSubject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=\"UTF-8\"",
		"Content-Transfer-Encoding: 8bit",
		"",
		body,
		"",
	}
	return strings.Join(lines, "\r\n")
}
