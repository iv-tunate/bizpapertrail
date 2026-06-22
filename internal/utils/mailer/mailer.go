package mailer

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type Mailer struct {
	apiKey      string
	senderEmail string
	senderName  string
	client      *http.Client
}

func NewMailer() (*Mailer, error) {
	apiKey := os.Getenv("BREVO_API_KEY")
	senderEmail := os.Getenv("BREVO_SENDER_EMAIL")
	senderName := os.Getenv("BREVO_SENDER_NAME")

	if apiKey == "" || senderEmail == "" || senderName == "" {
		return nil, fmt.Errorf("mailer initialization failed: missing required BREVO env variables")
	}

	return &Mailer{
		apiKey:      apiKey,
		senderEmail: senderEmail,
		senderName:  senderName,
		client: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 20,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}, nil
}

func (m *Mailer) SendMailWithBrevo(ctx context.Context, toEmail, toName, subject, content string) error {
	payload := BrevoPayload{
		Sender:      BrevoRecipient{Email: m.senderEmail, Name: m.senderName},
		To:          []BrevoRecipient{{Email: toEmail, Name: toName}},
		Subject:     subject,
		HtmlContent: content,
	}

	err := m.dispatch(ctx, payload)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to send standard email", "error", err, "to", toEmail, "subject", subject)
		return err
	}

	slog.InfoContext(ctx, "Standard email sent successfully", "to", toEmail, "subject", subject)
	return nil
}

func (m *Mailer) SendBrevoMailWithAttachment(ctx context.Context, toEmail, toName, subject, content string, fileBytes []byte, fileName string) error {
	if len(fileBytes) == 0 {
		return fmt.Errorf("cannot send email attachment: file buffer is empty")
	}

	payload := BrevoPayload{
		Sender:      BrevoRecipient{Email: m.senderEmail, Name: m.senderName},
		To:          []BrevoRecipient{{Email: toEmail, Name: toName}},
		Subject:     subject,
		HtmlContent: content,
		Attachments: []BrevoAttachment{
			{
				Name:    fileName,
				Content: base64.StdEncoding.EncodeToString(fileBytes),
			},
		},
	}

	err := m.dispatch(ctx, payload)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to send email with attachment", "error", err, "to", toEmail, "file", fileName)
		return err
	}

	slog.InfoContext(ctx, "Email with attachment sent successfully", "to", toEmail, "file", fileName)
	return nil
}

func (m *Mailer) dispatch(ctx context.Context, payload BrevoPayload) error {
	url := "https://api.brevo.com/v3/smtp/email"

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal email payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create http request: %w", err)
	}

	req.Header.Set("accept", "application/json")
	req.Header.Set("api-key", m.apiKey)
	req.Header.Set("content-type", "application/json")

	resp, err := m.client.Do(req)
	if err != nil {
		return fmt.Errorf("network dispatch failure: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errorResponse map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errorResponse)
		return fmt.Errorf("brevo api rejected request with status %d: %v", resp.StatusCode, errorResponse)
	}

	return nil
}
