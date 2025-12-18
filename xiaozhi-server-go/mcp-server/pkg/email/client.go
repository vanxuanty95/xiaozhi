package email

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/emersion/go-message/mail"
)

// Client handles email operations (IMAP and SMTP)
type Client struct {
	provider     string // "gmail" for Gmail OAuth2, otherwise smtp/imap
	refreshToken string

	imapServer string
	imapPort   int
	smtpServer string
	smtpPort   int
	username   string
	password   string
	useSSL     bool
}

// NewClient creates a new email client from credentials map
func NewClient(credentials map[string]interface{}) (*Client, error) {
	c := &Client{}

	// Gmail OAuth2 path (preferred for this project)
	if p, ok := credentials["provider"].(string); ok && strings.ToLower(strings.TrimSpace(p)) == "gmail" {
		rt, _ := credentials["refresh_token"].(string)
		rt = strings.TrimSpace(rt)
		if rt == "" {
			return nil, fmt.Errorf("gmail refresh_token not found in credentials")
		}
		c.provider = "gmail"
		c.refreshToken = rt
		return c, nil
	}
	if rt, ok := credentials["refresh_token"].(string); ok && strings.TrimSpace(rt) != "" {
		c.provider = "gmail"
		c.refreshToken = strings.TrimSpace(rt)
		return c, nil
	}

	// Extract IMAP settings
	if val, ok := credentials["imap_server"].(string); ok {
		c.imapServer = val
	} else if val, ok := credentials["email_imap_server"].(string); ok {
		c.imapServer = val
	} else {
		return nil, fmt.Errorf("IMAP server not found in credentials")
	}

	if val, ok := credentials["imap_port"].(string); ok {
		if port, err := strconv.Atoi(val); err == nil {
			c.imapPort = port
		} else {
			c.imapPort = 993
		}
	} else if val, ok := credentials["email_imap_port"].(string); ok {
		if port, err := strconv.Atoi(val); err == nil {
			c.imapPort = port
		} else {
			c.imapPort = 993
		}
	} else {
		c.imapPort = 993
	}

	// Extract SMTP settings
	if val, ok := credentials["smtp_server"].(string); ok {
		c.smtpServer = val
	} else if val, ok := credentials["email_smtp_server"].(string); ok {
		c.smtpServer = val
	} else {
		return nil, fmt.Errorf("SMTP server not found in credentials")
	}

	if val, ok := credentials["smtp_port"].(string); ok {
		if port, err := strconv.Atoi(val); err == nil {
			c.smtpPort = port
		} else {
			c.smtpPort = 587
		}
	} else if val, ok := credentials["email_smtp_port"].(string); ok {
		if port, err := strconv.Atoi(val); err == nil {
			c.smtpPort = port
		} else {
			c.smtpPort = 587
		}
	} else {
		c.smtpPort = 587
	}

	// Extract username and password
	if val, ok := credentials["username"].(string); ok {
		c.username = val
	} else if val, ok := credentials["email_username"].(string); ok {
		c.username = val
	} else {
		return nil, fmt.Errorf("username not found in credentials")
	}

	if val, ok := credentials["password"].(string); ok {
		c.password = val
	} else if val, ok := credentials["email_password"].(string); ok {
		c.password = val
	} else {
		return nil, fmt.Errorf("password not found in credentials")
	}

	// Extract SSL setting
	if val, ok := credentials["use_ssl"].(string); ok {
		c.useSSL = strings.ToLower(val) == "true"
	} else if val, ok := credentials["email_use_ssl"].(string); ok {
		c.useSSL = strings.ToLower(val) == "true"
	} else {
		c.useSSL = true // Default to SSL
	}

	return c, nil
}

// EmailMessage represents an email message
type EmailMessage struct {
	From    string
	To      string
	Subject string
	Body    string
	Date    time.Time
}

// FetchEmails fetches emails from the IMAP server
func (c *Client) FetchEmails(limit int) ([]EmailMessage, error) {
	if c.provider == "gmail" {
		return nil, fmt.Errorf("FetchEmails not supported for Gmail OAuth2 credentials yet")
	}
	var imapClient *client.Client
	var err error

	addr := fmt.Sprintf("%s:%d", c.imapServer, c.imapPort)

	if c.useSSL {
		imapClient, err = client.DialTLS(addr, nil)
	} else {
		imapClient, err = client.Dial(addr)
		if err == nil {
			// Start TLS if available
			caps, capErr := imapClient.Capability()
			if capErr == nil && caps["STARTTLS"] {
				err = imapClient.StartTLS(&tls.Config{ServerName: c.imapServer})
			}
		}
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to IMAP server: %w", err)
	}
	defer imapClient.Logout()

	// Login
	if err := imapClient.Login(c.username, c.password); err != nil {
		return nil, fmt.Errorf("failed to login: %w", err)
	}

	// Select INBOX
	mbox, err := imapClient.Select("INBOX", false)
	if err != nil {
		return nil, fmt.Errorf("failed to select INBOX: %w", err)
	}

	if mbox.Messages == 0 {
		return []EmailMessage{}, nil
	}

	// Calculate how many messages to fetch
	seqSet := new(imap.SeqSet)
	start := uint32(1)
	if mbox.Messages > uint32(limit) {
		start = mbox.Messages - uint32(limit) + 1
	}
	seqSet.AddRange(start, mbox.Messages)

	// Fetch messages
	messages := make(chan *imap.Message, limit)
	done := make(chan error, 1)
	go func() {
		done <- imapClient.Fetch(seqSet, []imap.FetchItem{imap.FetchEnvelope, imap.FetchItem("BODY[]")}, messages)
	}()

	var emails []EmailMessage
	for msg := range messages {
		email := EmailMessage{
			From:    msg.Envelope.From[0].Address(),
			Subject: msg.Envelope.Subject,
			Date:    msg.Envelope.Date,
		}

		if len(msg.Envelope.To) > 0 {
			email.To = msg.Envelope.To[0].Address()
		}

		// Parse body
		for _, literal := range msg.Body {
			bodyReader := literal
			mr, err := mail.CreateReader(bodyReader)
			if err != nil {
				continue
			}

			// Read text parts
			for {
				p, err := mr.NextPart()
				if err == io.EOF {
					break
				}
				if err != nil {
					continue
				}

				switch p.Header.(type) {
				case *mail.InlineHeader:
					b, _ := io.ReadAll(p.Body)
					email.Body = string(b)
				case *mail.AttachmentHeader:
					// Skip attachments for now
				}
			}
		}

		emails = append(emails, email)
	}

	if err := <-done; err != nil {
		return nil, fmt.Errorf("failed to fetch messages: %w", err)
	}

	// Reverse to get newest first
	for i, j := 0, len(emails)-1; i < j; i, j = i+1, j-1 {
		emails[i], emails[j] = emails[j], emails[i]
	}

	return emails, nil
}

// SendEmail sends an email via SMTP
func (c *Client) SendEmail(to, subject, body string) error {
	if c.provider == "gmail" {
		return c.sendViaGmailAPI(to, subject, body)
	}
	// Setup authentication
	auth := smtp.PlainAuth("", c.username, c.password, c.smtpServer)

	// Create message
	msg := []byte(fmt.Sprintf("To: %s\r\n", to) +
		fmt.Sprintf("Subject: %s\r\n", subject) +
		"\r\n" +
		body + "\r\n")

	addr := fmt.Sprintf("%s:%d", c.smtpServer, c.smtpPort)

	if c.useSSL && c.smtpPort == 465 {
		// SSL connection
		tlsConfig := &tls.Config{
			ServerName: c.smtpServer,
		}
		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}
		defer conn.Close()

		smtpClient, err := smtp.NewClient(conn, c.smtpServer)
		if err != nil {
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
		defer smtpClient.Close()

		if err = smtpClient.Auth(auth); err != nil {
			return fmt.Errorf("failed to authenticate: %w", err)
		}

		if err = smtpClient.Mail(c.username); err != nil {
			return fmt.Errorf("failed to set sender: %w", err)
		}

		if err = smtpClient.Rcpt(to); err != nil {
			return fmt.Errorf("failed to set recipient: %w", err)
		}

		w, err := smtpClient.Data()
		if err != nil {
			return fmt.Errorf("failed to open data: %w", err)
		}

		_, err = w.Write(msg)
		if err != nil {
			return fmt.Errorf("failed to write message: %w", err)
		}

		err = w.Close()
		if err != nil {
			return fmt.Errorf("failed to close data: %w", err)
		}

		return smtpClient.Quit()
	} else {
		// STARTTLS connection
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}
		defer conn.Close()

		smtpClient, err := smtp.NewClient(conn, c.smtpServer)
		if err != nil {
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
		defer smtpClient.Close()

		if c.useSSL {
			tlsConfig := &tls.Config{
				ServerName: c.smtpServer,
			}
			if err = smtpClient.StartTLS(tlsConfig); err != nil {
				return fmt.Errorf("failed to start TLS: %w", err)
			}
		}

		if err = smtpClient.Auth(auth); err != nil {
			return fmt.Errorf("failed to authenticate: %w", err)
		}

		if err = smtpClient.Mail(c.username); err != nil {
			return fmt.Errorf("failed to set sender: %w", err)
		}

		if err = smtpClient.Rcpt(to); err != nil {
			return fmt.Errorf("failed to set recipient: %w", err)
		}

		w, err := smtpClient.Data()
		if err != nil {
			return fmt.Errorf("failed to open data: %w", err)
		}

		_, err = w.Write(msg)
		if err != nil {
			return fmt.Errorf("failed to write message: %w", err)
		}

		err = w.Close()
		if err != nil {
			return fmt.Errorf("failed to close data: %w", err)
		}

		return smtpClient.Quit()
	}
}
