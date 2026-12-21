// Package bot handles Telegram webhooks that reach AWS Lambda
// through a Lambda Function URL or API Gateway HTTP API (payload v2.0).
package bot

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/fre5h/day-of-war-telegram-bot/internal/card"
	"github.com/fre5h/day-of-war-telegram-bot/internal/telegram"
)

// secretHeader is the header in which Telegram sends the secret_token from setWebhook.
// Payload v2.0 lowercases header names.
const secretHeader = "x-telegram-bot-api-secret-token"

type Update struct {
	UpdateID int64    `json:"update_id"`
	Message  *Message `json:"message"`
}

type Message struct {
	MessageID       int64  `json:"message_id"`
	MessageThreadID int64  `json:"message_thread_id"`
	IsTopicMessage  bool   `json:"is_topic_message"`
	Chat            Chat   `json:"chat"`
	Text            string `json:"text"`
}

type Chat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type PhotoSender interface {
	SendPhoto(ctx context.Context, p telegram.Photo) error
}

type Handler struct {
	Sender      PhotoSender
	SecretToken string
	Now         func() time.Time
}

// Handle is the entry point for lambda.Start.
func (h *Handler) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if req.RequestContext.HTTP.Method != "" && req.RequestContext.HTTP.Method != http.MethodPost {
		return status(http.StatusMethodNotAllowed), nil
	}

	if h.SecretToken != "" {
		got := req.Headers[secretHeader]
		if subtle.ConstantTimeCompare([]byte(got), []byte(h.SecretToken)) != 1 {
			slog.WarnContext(ctx, "rejected request with invalid secret token")
			return status(http.StatusUnauthorized), nil
		}
	}

	body := []byte(req.Body)
	if req.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(req.Body)
		if err != nil {
			slog.ErrorContext(ctx, "decode base64 body", "error", err)
			return status(http.StatusBadRequest), nil
		}
		body = decoded
	}

	var update Update
	if err := json.Unmarshal(body, &update); err != nil {
		slog.ErrorContext(ctx, "decode update", "error", err)
		// 200, so Telegram does not redeliver a broken update.
		return status(http.StatusOK), nil
	}

	msg := update.Message
	if msg == nil {
		return status(http.StatusOK), nil
	}

	name := commandName(msg.Text)
	if name == "start" {
		slog.InfoContext(ctx, "answered command", "command", name, "update_id", update.UpdateID,
			"chat_id", msg.Chat.ID, "chat_type", msg.Chat.Type, "message_id", msg.MessageID)
		return webhookReply(msg, startText)
	}

	render, ok := commands[name]
	if !ok {
		return status(http.StatusOK), nil
	}

	now := time.Now
	if h.Now != nil {
		now = h.Now
	}

	img, err := render(now())
	if err != nil {
		return events.APIGatewayV2HTTPResponse{}, err
	}

	// The image is sent as a separate message, not as a reply to the command.
	photo := telegram.Photo{
		ChatID:   msg.Chat.ID,
		Filename: name + ".png",
		Data:     img,
	}

	// In forum topics, post in the same topic.
	if msg.IsTopicMessage {
		photo.ThreadID = msg.MessageThreadID
	}

	log := slog.With("command", name, "update_id", update.UpdateID, "chat_id", msg.Chat.ID, "chat_type", msg.Chat.Type, "message_id", msg.MessageID)

	// Only log send errors: on a non-200 response Telegram would redeliver
	// the update, and the user could get duplicates.
	if err := h.Sender.SendPhoto(ctx, photo); err != nil {
		log.ErrorContext(ctx, "send photo", "error", err)
		return status(http.StatusOK), nil
	}

	log.InfoContext(ctx, "answered command")

	return status(http.StatusOK), nil
}

// startText is the reply to /start.
const startText = `Доступні команди:
/day - Який сьогодні день війни?
/day_en - Який сьогодні день війни? (англійською мовою)
/infographics - Порівняння з іншими війнами.
/infographics_en - Порівняння з іншими війнами. (англійською мовою)`

// webhookReply answers the update with a text message in the webhook response body,
// so Telegram sends it without an extra Bot API request.
func webhookReply(msg *Message, text string) (events.APIGatewayV2HTTPResponse, error) {
	reply := map[string]any{
		"method":  "sendMessage",
		"chat_id": msg.Chat.ID,
		"text":    text,
	}

	// In forum topics, post in the same topic.
	if msg.IsTopicMessage {
		reply["message_thread_id"] = msg.MessageThreadID
	}

	body, err := json.Marshal(reply)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{}, err
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(body),
	}, nil
}

// commands maps bot commands to the images they reply with.
var commands = map[string]func(time.Time) ([]byte, error){
	"day":             dayImage(card.Ukrainian),
	"infographics":    infographicsImage(card.Ukrainian),
	"day_en":          dayImage(card.English),
	"infographics_en": infographicsImage(card.English),
}

func dayImage(l *card.Lang) func(time.Time) ([]byte, error) {
	return func(now time.Time) ([]byte, error) { return card.RenderPNG(card.ForDate(now, l)) }
}

func infographicsImage(l *card.Lang) func(time.Time) ([]byte, error) {
	return func(now time.Time) ([]byte, error) { return card.RenderInfographicsPNG(now, l) }
}

// commandName returns the lowercased command name without "/" and "@bot":
// "/Day@SomeBot args" → "day". For plain text it returns "".
func commandName(text string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(text), " ")
	cmd, _, _ := strings.Cut(first, "@")
	name, ok := strings.CutPrefix(cmd, "/")
	if !ok {
		return ""
	}
	return strings.ToLower(name)
}

func status(code int) events.APIGatewayV2HTTPResponse {
	return events.APIGatewayV2HTTPResponse{StatusCode: code}
}
