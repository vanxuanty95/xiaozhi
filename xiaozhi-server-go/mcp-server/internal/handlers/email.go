package handlers

import (
	"context"
	"fmt"
	"log"
	"net/mail"
	"strings"
	"time"

	"xiaozhi-mcp-server/pkg/email"

	"github.com/mark3labs/mcp-go/mcp"
)

// EmailHandler handles email-related requests
type EmailHandler struct{}

// NewEmailHandler creates a new email handler
func NewEmailHandler() *EmailHandler {
	return &EmailHandler{}
}

// CheckEmailHandler handles check_email tool
type CheckEmailHandler struct {
	*EmailHandler
}

// NewCheckEmailHandler creates a new check email handler
func NewCheckEmailHandler() *CheckEmailHandler {
	return &CheckEmailHandler{
		EmailHandler: NewEmailHandler(),
	}
}

// Name returns the tool name
func (h *CheckEmailHandler) Name() string {
	return "check_email"
}

// Description returns the tool description
func (h *CheckEmailHandler) Description() string {
	return "Check and retrieve email messages from the configured email account"
}

// InputSchema returns the JSON schema for tool parameters
func (h *CheckEmailHandler) InputSchema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"limit": map[string]interface{}{
				"type":        "number",
				"description": "Maximum number of emails to retrieve (default: 10)",
			},
		},
		Required: []string{},
	}
}

// Handle executes the check email tool
func (h *CheckEmailHandler) Handle(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Printf("[Handler] 📧 CheckEmailHandler: Starting to check emails")

	// Extract credentials from args (passed by main server from database)
	credentials, _ := args["_credentials"].(map[string]interface{})

	// Remove credentials from args to avoid exposing them in logs
	delete(args, "_credentials")

	limit := 10
	if limitVal, ok := args["limit"].(float64); ok {
		limit = int(limitVal)
	}
	log.Printf("[Handler] 📧 CheckEmailHandler: Requested email limit: %d", limit)

	if credentials == nil {
		log.Printf("[Handler] ⚠️  CheckEmailHandler: Email credentials not configured")
		message := fmt.Sprintf(
			"Email service is not yet configured. Please configure email credentials in the service credentials page. (Requested limit: %d)",
			limit,
		)
		return mcp.NewToolResultText(message), nil
	}

	log.Printf("[Handler] 📧 CheckEmailHandler: Creating email client")
	// Create email client
	emailClient, err := email.NewClient(credentials)
	if err != nil {
		log.Printf("[Handler] ❌ CheckEmailHandler: Failed to create email client: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create email client: %v", err)), nil
	}

	log.Printf("[Handler] 📧 CheckEmailHandler: Fetching emails (limit: %d)", limit)
	// Fetch emails
	emails, err := emailClient.FetchEmails(limit)
	if err != nil {
		log.Printf("[Handler] ❌ CheckEmailHandler: Failed to fetch emails: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to fetch emails: %v", err)), nil
	}

	log.Printf("[Handler] 📧 CheckEmailHandler: Fetched %d email(s)", len(emails))

	if len(emails) == 0 {
		log.Printf("[Handler] 📧 CheckEmailHandler: No emails found in inbox")
		return mcp.NewToolResultText("No emails found in inbox."), nil
	}

	log.Printf("[Handler] 📧 CheckEmailHandler: Formatting response for %d email(s)", len(emails))
	// Format response
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d email(s):\n\n", len(emails)))
	for i, msg := range emails {
		sb.WriteString(fmt.Sprintf("%d. From: %s\n", i+1, msg.From))
		sb.WriteString(fmt.Sprintf("   Subject: %s\n", msg.Subject))
		sb.WriteString(fmt.Sprintf("   Date: %s\n", msg.Date.Format(time.RFC822)))
		if msg.Body != "" {
			bodyPreview := msg.Body
			if len(bodyPreview) > 200 {
				bodyPreview = bodyPreview[:200] + "..."
			}
			sb.WriteString(fmt.Sprintf("   Preview: %s\n", bodyPreview))
		}
		sb.WriteString("\n")
	}

	log.Printf("[Handler] ✅ CheckEmailHandler: Successfully formatted email list")
	return mcp.NewToolResultText(sb.String()), nil
}

// SendEmailHandler handles send_email tool
type SendEmailHandler struct {
	*EmailHandler
}

// NewSendEmailHandler creates a new send email handler
func NewSendEmailHandler() *SendEmailHandler {
	return &SendEmailHandler{
		EmailHandler: NewEmailHandler(),
	}
}

// Name returns the tool name
func (h *SendEmailHandler) Name() string {
	return "send_email"
}

// Description returns the tool description
func (h *SendEmailHandler) Description() string {
	return "Send an email message"
}

// InputSchema returns the JSON schema for tool parameters
func (h *SendEmailHandler) InputSchema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"to": map[string]interface{}{
				"type":        "string",
				"description": "Recipient (trusted contact name/alias, or trusted contact email address)",
			},
			"subject": map[string]interface{}{
				"type":        "string",
				"description": "Email subject",
			},
			"body": map[string]interface{}{
				"type":        "string",
				"description": "Email body content",
			},
		},
		Required: []string{"to", "subject", "body"},
	}
}

// Handle executes the send email tool
func (h *SendEmailHandler) Handle(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Printf("[Handler] 📤 SendEmailHandler: Starting to send email")

	// Extract credentials from args (passed by main server from database)
	credentials, _ := args["_credentials"].(map[string]interface{})
	trustedContactsRaw, _ := args["_trusted_contacts"]
	senderName, _ := args["_sender_name"].(string)

	// Remove credentials from args to avoid exposing them in logs
	delete(args, "_credentials")
	delete(args, "_trusted_contacts")
	delete(args, "_sender_name")

	to, _ := args["to"].(string)
	subject, _ := args["subject"].(string)
	body, _ := args["body"].(string)

	log.Printf("[Handler] 📤 SendEmailHandler: Parameters - To: %s, Subject: %s, Body length: %d",
		to, subject, len(body))

	if to == "" || subject == "" || body == "" {
		log.Printf("[Handler] ❌ SendEmailHandler: Missing required parameters")
		return mcp.NewToolResultError("Missing required parameters: to, subject, and body are required"), nil
	}

	if credentials == nil {
		log.Printf("[Handler] ⚠️  SendEmailHandler: Email credentials not configured")
		message := fmt.Sprintf(
			"Email service is not yet configured. Please configure email credentials in the service credentials page. (Would send to: %s, subject: %s)",
			to,
			subject,
		)
		return mcp.NewToolResultText(message), nil
	}

	// Enforce trusted-only sending policy using injected trusted contacts.
	resolvedEmail, displayName, resolveErr := resolveTrustedRecipient(to, trustedContactsRaw)
	if resolveErr != "" {
		log.Printf("[Handler] ❌ SendEmailHandler: Recipient not allowed: %s", resolveErr)
		return mcp.NewToolResultError(resolveErr), nil
	}

	// Fill common signature placeholder and normalize soft-wrapped newlines.
	body = fillSenderPlaceholders(body, senderName)
	body = normalizeSoftWrappedBody(body)

	log.Printf("[Handler] 📤 SendEmailHandler: Creating email client")
	// Create email client
	emailClient, err := email.NewClient(credentials)
	if err != nil {
		log.Printf("[Handler] ❌ SendEmailHandler: Failed to create email client: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create email client: %v", err)), nil
	}

	log.Printf("[Handler] 📤 SendEmailHandler: Sending email to %s", resolvedEmail)
	// Send email
	err = emailClient.SendEmail(resolvedEmail, subject, body)
	if err != nil {
		log.Printf("[Handler] ❌ SendEmailHandler: Failed to send email: %v", err)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to send email: %v", err)), nil
	}

	if displayName != "" {
		log.Printf("[Handler] ✅ SendEmailHandler: Email sent successfully to %s (%s)", displayName, resolvedEmail)
		return mcp.NewToolResultText(fmt.Sprintf("Email sent successfully to %s", displayName)), nil
	}
	log.Printf("[Handler] ✅ SendEmailHandler: Email sent successfully to %s", resolvedEmail)
	return mcp.NewToolResultText(fmt.Sprintf("Email sent successfully to %s", resolvedEmail)), nil
}

type trustedContact struct {
	Name    string
	Email   string
	Aliases []string
}

func normalizeContactKey(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func parseTrustedContacts(raw interface{}) []trustedContact {
	arr, ok := raw.([]interface{})
	if !ok || len(arr) == 0 {
		return nil
	}
	out := make([]trustedContact, 0, len(arr))
	for _, item := range arr {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		emailAddr, _ := m["email"].(string)
		aliasesStr, _ := m["aliases"].(string)

		tc := trustedContact{
			Name:  strings.TrimSpace(name),
			Email: strings.TrimSpace(emailAddr),
		}
		if aliasesStr != "" {
			parts := strings.Split(aliasesStr, ",")
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if p != "" {
					tc.Aliases = append(tc.Aliases, p)
				}
			}
		}
		if tc.Name == "" && tc.Email == "" {
			continue
		}
		out = append(out, tc)
	}
	return out
}

func isEmailAddress(s string) bool {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "@") {
		return false
	}
	_, err := mail.ParseAddress(s)
	return err == nil
}

// resolveTrustedRecipient enforces trusted-only policy:
// - If input is an email, it must exist in trusted contacts (email match).
// - If input is a name/alias, it must resolve to exactly one trusted contact.
func resolveTrustedRecipient(input string, trustedContactsRaw interface{}) (resolvedEmail string, displayName string, errMsg string) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", "", "Missing recipient"
	}

	contacts := parseTrustedContacts(trustedContactsRaw)
	if len(contacts) == 0 {
		return "", "", "No trusted contacts configured. Please add the recipient to Trusted Contacts first."
	}

	// If input is an email, allow only if it is in trusted contacts.
	if isEmailAddress(input) {
		key := normalizeContactKey(input)
		for _, c := range contacts {
			if normalizeContactKey(c.Email) == key && c.Email != "" {
				if c.Name != "" {
					return c.Email, c.Name, ""
				}
				return c.Email, "", ""
			}
		}
		return "", "", "Recipient email is not in Trusted Contacts. Please add it first."
	}

	// Otherwise treat input as name/alias.
	key := normalizeContactKey(input)
	matches := make([]trustedContact, 0, 2)
	for _, c := range contacts {
		if normalizeContactKey(c.Name) == key && c.Email != "" {
			matches = append(matches, c)
			continue
		}
		for _, a := range c.Aliases {
			if normalizeContactKey(a) == key && c.Email != "" {
				matches = append(matches, c)
				break
			}
		}
	}

	if len(matches) == 0 {
		return "", "", fmt.Sprintf("Recipient '%s' is not in Trusted Contacts. Please add it first.", input)
	}
	if len(matches) > 1 {
		// Keep the message short to avoid leaking too much; list names/emails briefly.
		var parts []string
		for i, m := range matches {
			if i >= 5 {
				break
			}
			if m.Name != "" {
				parts = append(parts, fmt.Sprintf("%s (%s)", m.Name, m.Email))
			} else {
				parts = append(parts, m.Email)
			}
		}
		return "", "", fmt.Sprintf("Multiple trusted contacts match '%s': %s. Please be more specific.", input, strings.Join(parts, ", "))
	}

	return matches[0].Email, matches[0].Name, ""
}

func fillSenderPlaceholders(body string, senderName string) string {
	senderName = strings.TrimSpace(senderName)
	if senderName == "" {
		return body
	}
	// Keep it minimal and explicit to avoid unintended replacements.
	body = strings.ReplaceAll(body, "[Your Name]", senderName)
	body = strings.ReplaceAll(body, "[your name]", senderName)
	body = strings.ReplaceAll(body, "[Tên bạn]", senderName)
	return body
}

// normalizeSoftWrappedBody joins single newlines that look like soft-wraps, while keeping
// paragraph breaks. This avoids emails containing mid-sentence line breaks like:
// "chu đáo mọi\nthứ" -> "chu đáo mọi thứ".
func normalizeSoftWrappedBody(body string) string {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.Split(body, "\n")

	var out []string
	cur := ""

	flush := func() {
		if cur != "" {
			out = append(out, cur)
			cur = ""
		}
	}

	for _, raw := range lines {
		line := strings.TrimRight(raw, " \t")
		lineTrim := strings.TrimSpace(line)

		// Empty line => paragraph break
		if lineTrim == "" {
			flush()
			// Keep at most one blank line in a row
			if len(out) == 0 || out[len(out)-1] != "" {
				out = append(out, "")
			}
			continue
		}

		if cur == "" {
			cur = lineTrim
			continue
		}

		if shouldJoinSoftWrap(cur, lineTrim) {
			cur = cur + " " + lineTrim
		} else {
			flush()
			cur = lineTrim
		}
	}
	flush()

	// Trim trailing blank lines
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n")
}

func shouldJoinSoftWrap(prev string, next string) bool {
	prev = strings.TrimSpace(prev)
	next = strings.TrimSpace(next)
	if prev == "" || next == "" {
		return false
	}

	// Don't join if next looks like a list/bullet/quote
	if strings.HasPrefix(next, "-") || strings.HasPrefix(next, "*") || strings.HasPrefix(next, ">") {
		return false
	}
	if len(next) >= 2 && next[0] >= '0' && next[0] <= '9' && (next[1] == '.' || next[1] == ')') {
		return false
	}

	// Don't join if previous line ends with sentence-ending punctuation.
	lastRune := rune(0)
	for _, r := range prev {
		lastRune = r
	}
	switch lastRune {
	case '.', '!', '?', ':', ';', '。', '！', '？', '：', '；':
		return false
	}

	return true
}
