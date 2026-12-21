package bot

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/png"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/fre5h/day-of-war-telegram-bot/internal/telegram"
	"github.com/fre5h/day-of-war-telegram-bot/internal/util"
)

var fixedNow = time.Date(2026, 12, 21, 12, 0, 0, 0, util.Kyiv)

type fakeSender struct {
	sent []telegram.Photo
	err  error
}

func (f *fakeSender) SendPhoto(_ context.Context, p telegram.Photo) error {
	f.sent = append(f.sent, p)
	return f.err
}

func newHandler() (*Handler, *fakeSender) {
	s := &fakeSender{}
	return &Handler{Sender: s, Now: func() time.Time { return fixedNow }}, s
}

func request(body string) events.APIGatewayV2HTTPRequest {
	req := events.APIGatewayV2HTTPRequest{Body: body, Headers: map[string]string{}}
	req.RequestContext.HTTP.Method = http.MethodPost
	return req
}

const dayUpdate = `{"update_id":1,"message":{"message_id":42,"chat":{"id":-100500},"text":"/day@DayOfWarBot"}}`

func TestHandleDayCommand(t *testing.T) {
	h, s := newHandler()

	resp, err := h.Handle(context.Background(), request(dayUpdate))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if len(s.sent) != 1 {
		t.Fatalf("sent %d photos, want 1", len(s.sent))
	}
	got := s.sent[0]
	if got.ChatID != -100500 || got.ThreadID != 0 || got.Filename != "day.png" {
		t.Errorf("unexpected photo: %+v", got)
	}
	if _, err := png.Decode(bytes.NewReader(got.Data)); err != nil {
		t.Errorf("photo is not a PNG: %v", err)
	}
}

func TestHandleSendError(t *testing.T) {
	h, s := newHandler()
	s.err = errors.New("telegram is down")

	resp, err := h.Handle(context.Background(), request(dayUpdate))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Errorf("got %d, %v; want 200 so Telegram does not redeliver", resp.StatusCode, err)
	}
}

func TestHandleBase64Body(t *testing.T) {
	h, s := newHandler()
	req := request(base64.StdEncoding.EncodeToString([]byte(dayUpdate)))
	req.IsBase64Encoded = true

	resp, _ := h.Handle(context.Background(), req)
	if resp.StatusCode != http.StatusOK || len(s.sent) != 1 {
		t.Fatalf("got %d, sent %d", resp.StatusCode, len(s.sent))
	}
}

func TestHandleIgnoresOtherUpdates(t *testing.T) {
	h, s := newHandler()
	for _, body := range []string{
		`{"update_id":1,"message":{"message_id":1,"chat":{"id":1},"text":"привіт"}}`,
		`{"update_id":1,"message":{"message_id":1,"chat":{"id":1},"text":"/days"}}`,
		`{"update_id":1,"edited_message":{"message_id":1,"chat":{"id":1},"text":"/day"}}`,
		`not json`,
	} {
		resp, err := h.Handle(context.Background(), request(body))
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Errorf("body %q: got %d %v", body, resp.StatusCode, err)
		}
	}
	if len(s.sent) != 0 {
		t.Errorf("sent %d photos, want 0", len(s.sent))
	}
}

func TestHandleSecretToken(t *testing.T) {
	h, s := newHandler()
	h.SecretToken = "s3cret"

	resp, _ := h.Handle(context.Background(), request(dayUpdate))
	if resp.StatusCode != http.StatusUnauthorized || len(s.sent) != 0 {
		t.Errorf("without token: status = %d, sent %d", resp.StatusCode, len(s.sent))
	}

	req := request(dayUpdate)
	req.Headers[secretHeader] = "s3cret"
	resp, _ = h.Handle(context.Background(), req)
	if resp.StatusCode != http.StatusOK || len(s.sent) != 1 {
		t.Errorf("with token: status = %d, sent %d", resp.StatusCode, len(s.sent))
	}
}

func TestHandleInfographicsCommand(t *testing.T) {
	h, s := newHandler()
	body := `{"update_id":2,"message":{"message_id":7,"chat":{"id":5},"text":"/infographics"}}`

	resp, err := h.Handle(context.Background(), request(body))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("got %d, %v", resp.StatusCode, err)
	}
	if len(s.sent) != 1 {
		t.Fatalf("sent %d photos, want 1", len(s.sent))
	}
	got := s.sent[0]
	if got.ChatID != 5 || got.Filename != "infographics.png" {
		t.Errorf("unexpected photo: %+v", got)
	}
	if _, err := png.Decode(bytes.NewReader(got.Data)); err != nil {
		t.Errorf("photo is not a PNG: %v", err)
	}
}

func TestHandleForumTopic(t *testing.T) {
	h, s := newHandler()
	body := `{"update_id":3,"message":{"message_id":9,"message_thread_id":4,"is_topic_message":true,"chat":{"id":5,"type":"supergroup"},"text":"/day"}}`

	if _, err := h.Handle(context.Background(), request(body)); err != nil {
		t.Fatal(err)
	}
	if len(s.sent) != 1 || s.sent[0].ThreadID != 4 {
		t.Errorf("sent = %+v", s.sent)
	}
}

func TestCommandName(t *testing.T) {
	for text, want := range map[string]string{
		"/day":                  "day",
		"/day@SomeBot":          "day",
		"  /day please ":        "day",
		"/DAY":                  "day",
		"/infographics@SomeBot": "infographics",
		"/days":                 "days",
		"day":                   "",
		"":                      "",
	} {
		if got := commandName(text); got != want {
			t.Errorf("commandName(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestHandleStartCommand(t *testing.T) {
	for _, tc := range []struct {
		name, update string
		threadID     int64
	}{
		{"private chat", `{"update_id":1,"message":{"message_id":1,"chat":{"id":7,"type":"private"},"text":"/start"}}`, 0},
		{"forum topic", `{"update_id":2,"message":{"message_id":2,"message_thread_id":4,"is_topic_message":true,"chat":{"id":-5},"text":"/start@DayOfWarBot"}}`, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, s := newHandler()

			resp, err := h.Handle(context.Background(), request(tc.update))
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusOK || resp.Headers["Content-Type"] != "application/json" {
				t.Fatalf("response = %+v", resp)
			}
			if len(s.sent) != 0 {
				t.Errorf("sent %d photos, want 0", len(s.sent))
			}
			var reply struct {
				Method   string `json:"method"`
				ChatID   int64  `json:"chat_id"`
				ThreadID int64  `json:"message_thread_id"`
				Text     string `json:"text"`
			}
			if err := json.Unmarshal([]byte(resp.Body), &reply); err != nil {
				t.Fatal(err)
			}
			wantChat := map[bool]int64{true: -5, false: 7}[tc.threadID != 0]
			if reply.Method != "sendMessage" || reply.ChatID != wantChat || reply.ThreadID != tc.threadID || reply.Text != startText {
				t.Errorf("reply = %+v", reply)
			}
		})
	}
}

func TestHandleEnglishCommands(t *testing.T) {
	for _, name := range []string{"day_en", "infographics_en"} {
		h, s := newHandler()
		body := `{"update_id":3,"message":{"message_id":8,"chat":{"id":5},"text":"/` + name + `@DayOfWarBot"}}`

		resp, err := h.Handle(context.Background(), request(body))
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: got %d, %v", name, resp.StatusCode, err)
		}
		if len(s.sent) != 1 || s.sent[0].Filename != name+".png" {
			t.Fatalf("%s: sent %+v", name, s.sent)
		}
		if _, err := png.Decode(bytes.NewReader(s.sent[0].Data)); err != nil {
			t.Errorf("%s: photo is not a PNG: %v", name, err)
		}
	}
}
