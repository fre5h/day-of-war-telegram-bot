// Package telegram is a minimal Telegram Bot API client.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the Telegram Bot API address.
const DefaultBaseURL = "https://api.telegram.org"

// Client sends requests to the Bot API.
type Client struct {
	Token   string
	BaseURL string // defaults to DefaultBaseURL
	HTTP    *http.Client
}

// NewClient creates a client with the bot token.
func NewClient(token string) *Client {
	return &Client{Token: token, BaseURL: DefaultBaseURL, HTTP: &http.Client{Timeout: 15 * time.Second}}
}

// Photo is an image to send to a chat as a separate message.
type Photo struct {
	ChatID int64
	// ThreadID is the forum topic the command came from (0 for none).
	ThreadID int64
	Filename string
	Data     []byte
}

// SendPhoto uploads the image and sends it to the chat.
func (c *Client) SendPhoto(ctx context.Context, p Photo) error {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	fields := map[string]string{"chat_id": strconv.FormatInt(p.ChatID, 10)}
	if p.ThreadID != 0 {
		fields["message_thread_id"] = strconv.FormatInt(p.ThreadID, 10)
	}

	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			return err
		}
	}

	part, err := w.CreateFormFile("photo", p.Filename)
	if err != nil {
		return err
	}

	if _, err := part.Write(p.Data); err != nil {
		return err
	}

	if err := w.Close(); err != nil {
		return err
	}

	url := fmt.Sprintf("%s/bot%s/sendPhoto", c.BaseURL, c.Token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := c.HTTP.Do(req)
	if err != nil {
		// The net/http error contains the URL with the token, so do not expose it.
		return fmt.Errorf("sendPhoto: %w", redact(err, c.Token))
	}
	defer func() { _ = resp.Body.Close() }()

	var result struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}

	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("sendPhoto: HTTP %d: invalid response", resp.StatusCode)
	}

	if !result.OK {
		return fmt.Errorf("sendPhoto: HTTP %d: %s", resp.StatusCode, result.Description)
	}

	return nil
}

// redact removes the bot token from the error text.
func redact(err error, token string) error {
	if token == "" {
		return err
	}

	return errors.New(strings.ReplaceAll(err.Error(), token, "<token>"))
}
