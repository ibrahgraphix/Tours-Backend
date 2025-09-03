package util

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// SendEmail sends a plain-text email using SendGrid API if SENDGRID_API_KEY
// and SENDGRID_FROM_EMAIL are set. Otherwise it prints the message to stdout
// (dev fallback).
func SendEmail(toEmail, subject, body string) error {
	apiKey := os.Getenv("SENDGRID_API_KEY")
	from := os.Getenv("SENDGRID_FROM_EMAIL")

	// Dev fallback: no key or no from configured -> log to stdout and return nil
	if apiKey == "" || from == "" {
		fmt.Printf("DEV SendEmail: to=%s\nSubject: %s\n\n%s\n\n", toEmail, subject, body)
		return nil
	}

	// Build SendGrid JSON payload
	payload := map[string]interface{}{
		"personalizations": []map[string]interface{}{
			{
				"to": []map[string]string{
					{"email": toEmail},
				},
				"subject": subject,
			},
		},
		"from": map[string]string{
			"email": from,
		},
		"subject": subject,
		"content": []map[string]string{
			{"type": "text/plain", "value": body},
		},
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal sendgrid payload: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.sendgrid.com/v3/mail/send", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("create sendgrid request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("sendgrid request error: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		// success
		return nil
	}

	// Helpful error: include status + body (SendGrid often returns JSON explaining cause)
	// If 401/403, this is usually invalid API key or insufficient permissions (or blocked).
	// If 400, it might be sender not verified or bad payload.
	return fmt.Errorf("sendgrid error: status=%d body=%s", resp.StatusCode, string(respBody))
}
