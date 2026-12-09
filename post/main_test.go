package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMessage(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		textSet  bool
		stdin    string
		terminal bool
		want     string
		wantErr  bool
	}{
		{name: "--text", text: "  hi\n", textSet: true, want: "hi"},
		{name: "stdin", stdin: "from stdin\n", want: "from stdin"},
		{name: "端末で --text なし", terminal: true, wantErr: true},
		{name: "空", text: " ", textSet: true, wantErr: true},
		{name: "長すぎる", text: strings.Repeat("あ", maxTextLen+1), textSet: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := message(tt.text, tt.textSet, strings.NewReader(tt.stdin), tt.terminal)
			if tt.wantErr {
				var u usageError
				if !errors.As(err, &u) {
					t.Errorf("指定ミスにならない: %v", err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestRunUsage(t *testing.T) {
	t.Setenv("SLACK_WEBHOOK_URL", "")
	for _, args := range [][]string{nil, {"teams"}, {"slack", "extra"}, {"slack", "--nope"}, {"slack", "--text", "hi"}} {
		var u usageError
		if err := run(args, strings.NewReader(""), false); !errors.As(err, &u) {
			t.Errorf("%v: 指定ミスにならない: %v", args, err)
		}
	}
}

func TestSend(t *testing.T) {
	var (
		got   map[string]string
		calls int
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
	}))
	defer srv.Close()

	if err := send(context.Background(), srv.Client(), srv.URL, "*hello*"); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || got["text"] != "*hello*" || len(got) != 1 {
		t.Errorf("calls = %d, payload = %v", calls, got)
	}
}

func TestSendDoesNotRetryClientErrors(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		http.Error(w, "invalid_token", http.StatusForbidden)
	}))
	defer srv.Close()

	err := send(context.Background(), srv.Client(), srv.URL, "hi")
	if err == nil || calls != 1 || !strings.Contains(err.Error(), "invalid_token") {
		t.Errorf("err = %v, calls = %d", err, calls)
	}
}

func TestSendHidesWebhookURL(t *testing.T) {
	const webhook = "http://127.0.0.1:1/services/T000/B000/secret"
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := send(ctx, http.DefaultClient, webhook, "hi")
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("Webhook の URL がエラーに出ている: %v", err)
	}
}
