package telegram

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type request struct {
	path, chatID, threadID, filename, photo string
}

// fakeAPI records requests and answers them with the given bodies in order.
func fakeAPI(t *testing.T, responses ...string) (*Client, *[]request) {
	t.Helper()
	var got []request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
		}
		f, h, err := r.FormFile("photo")
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(f)
		got = append(got, request{
			path:     r.URL.Path,
			chatID:   r.FormValue("chat_id"),
			threadID: r.FormValue("message_thread_id"),
			filename: h.Filename,
			photo:    string(data),
		})
		resp := responses[min(len(got), len(responses))-1]
		if strings.Contains(resp, `"ok":false`) {
			w.WriteHeader(http.StatusBadRequest)
		}
		_, _ = w.Write([]byte(resp))
	}))
	t.Cleanup(srv.Close)

	c := NewClient("123:ABC")
	c.BaseURL = srv.URL
	return c, &got
}

func TestSendPhoto(t *testing.T) {
	c, got := fakeAPI(t, `{"ok":true,"result":{"message_id":43}}`)

	err := c.SendPhoto(context.Background(), Photo{ChatID: -100500, Filename: "day.png", Data: []byte("png-bytes")})
	if err != nil {
		t.Fatal(err)
	}
	if len(*got) != 1 {
		t.Fatalf("requests = %d", len(*got))
	}
	r := (*got)[0]
	if r.path != "/bot123:ABC/sendPhoto" {
		t.Errorf("path = %q", r.path)
	}
	if r.chatID != "-100500" || r.filename != "day.png" || r.photo != "png-bytes" || r.threadID != "" {
		t.Errorf("request = %+v", r)
	}
}

func TestSendPhotoThread(t *testing.T) {
	c, got := fakeAPI(t, `{"ok":true,"result":{"message_id":1}}`)

	if err := c.SendPhoto(context.Background(), Photo{ChatID: 1, ThreadID: 7, Filename: "day.png", Data: []byte("x")}); err != nil {
		t.Fatal(err)
	}
	if r := (*got)[0]; r.threadID != "7" {
		t.Errorf("request = %+v", r)
	}
}

func TestSendPhotoAPIError(t *testing.T) {
	c, got := fakeAPI(t, `{"ok":false,"description":"Bad Request: chat not found"}`)

	err := c.SendPhoto(context.Background(), Photo{ChatID: 1, Filename: "day.png", Data: []byte("x")})
	if err == nil || !strings.Contains(err.Error(), "chat not found") {
		t.Errorf("err = %v", err)
	}
	if len(*got) != 1 {
		t.Errorf("requests = %d, want 1", len(*got))
	}
}

func TestSendPhotoHidesToken(t *testing.T) {
	c := NewClient("123:SECRET")
	c.BaseURL = "http://127.0.0.1:1" // nothing listens here
	err := c.SendPhoto(context.Background(), Photo{ChatID: 1, Filename: "day.png", Data: []byte("x")})
	if err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Errorf("err = %v", err)
	}
}
