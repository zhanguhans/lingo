package common

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

type brevoEmailSender struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email"`
}

type brevoEmailRecipient struct {
	Email string `json:"email"`
}

type brevoEmailRequest struct {
	Sender      brevoEmailSender      `json:"sender"`
	To          []brevoEmailRecipient `json:"to"`
	Subject     string                `json:"subject"`
	HTMLContent string                `json:"htmlContent"`
}

// ValidateBrevoConfiguration is shared by provider activation and delivery.
// It checks local configuration only; saving settings never sends an email.
func ValidateBrevoConfiguration(apiKey, from string) error {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" || strings.ContainsAny(apiKey, "\r\n\x00") {
		return NewMessage("Brevo API key is not configured or invalid")
	}
	if strings.ContainsAny(from, "\r\n\x00") {
		return NewMessage("Brevo sender address is not configured or invalid")
	}
	if _, err := mail.ParseAddress(strings.TrimSpace(from)); err != nil {
		return NewMessage("Brevo sender address is not configured or invalid")
	}
	return nil
}

// API contract: https://developers.brevo.com/reference/sendtransacemail
// OWASP Authentication / Session Management / Forgot Password cheat sheets:
// do not expose credentials, verification codes or reset links in errors/logs.
// This transport does not change token expiry, single-use or session rules.
func sendBrevoEmail(apiKey, from, systemName, subject, receiver, content string) error {
	if err := ValidateBrevoConfiguration(apiKey, from); err != nil {
		return err
	}
	apiKey = strings.TrimSpace(apiKey)
	sender, _ := mail.ParseAddress(strings.TrimSpace(from))
	if sender.Name == "" {
		sender.Name = systemName
	}
	to := make([]brevoEmailRecipient, 0)
	for address := range strings.SplitSeq(receiver, ";") {
		recipient, err := mail.ParseAddress(strings.TrimSpace(address))
		if err != nil || len(to) >= 50 {
			return NewMessage("Invalid email address")
		}
		to = append(to, brevoEmailRecipient{Email: recipient.Address})
	}
	payload, err := Marshal(brevoEmailRequest{
		Sender: brevoEmailSender{
			Name:  sender.Name,
			Email: sender.Address,
		},
		To:          to,
		Subject:     subject,
		HTMLContent: content,
	})
	if err != nil {
		return NewMessage("Brevo request failed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.brevo.com/v3/smtp/email", bytes.NewReader(payload))
	if err != nil {
		return NewMessage("Brevo request failed")
	}
	req.Header.Set("api-key", apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := emailAPIClient.Do(req)
	if err != nil {
		SysError(LogText("Brevo request failed: error=%q", err))
		return NewMessage("Brevo request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// The reason (unverified sender, invalid key, quota) goes to the server
		// log only, because the error may reach whoever asked for the email.
		var failure struct {
			Code string `json:"code"`
		}
		_ = DecodeJson(io.LimitReader(resp.Body, 4096), &failure)
		SysError(LogText("Brevo rejected the email: status=%d code=%q", resp.StatusCode, failure.Code))
		return NewMessage("Brevo email delivery failed (HTTP {{status}})", map[string]any{"status": resp.StatusCode})
	}
	var result struct {
		MessageID string `json:"messageId"`
	}
	if err := DecodeJson(io.LimitReader(resp.Body, 4096), &result); err != nil || strings.TrimSpace(result.MessageID) == "" {
		return NewMessage("Invalid Brevo delivery response")
	}
	return nil
}
