package openrouter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/leanmind/sirvi-feedback/internal/feedback"
)

func TestCompleteSendsServerSidePromptAndKey(t *testing.T) {
	var got struct {
		Model          string             `json:"model"`
		ResponseFormat map[string]string  `json:"response_format"`
		Messages       []feedback.Message `json:"messages"`
	}
	var auth string
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"reply\":\"Hola\"}"}}]}`))
	}))
	defer provider.Close()

	client := New("secret-key", "deepseek/deepseek-chat", WithBaseURL(provider.URL))
	content, err := client.Complete(context.Background(), "system prompt",
		[]feedback.Message{{Role: "user", Content: "hola"}})

	if err != nil {
		t.Fatal(err)
	}
	if content != `{"reply":"Hola"}` {
		t.Fatalf("content = %q", content)
	}
	if auth != "Bearer secret-key" {
		t.Fatalf("Authorization = %q", auth)
	}
	if got.Model != "deepseek/deepseek-chat" || got.ResponseFormat["type"] != "json_object" {
		t.Fatalf("request = %+v", got)
	}
	if len(got.Messages) != 2 || got.Messages[0].Role != "system" || got.Messages[0].Content != "system prompt" {
		t.Fatalf("messages = %+v", got.Messages)
	}
}

func TestCompleteFailsOnProviderErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{name: "provider error status", status: http.StatusPaymentRequired, body: `{"error":{"message":"no credits"}}`},
		{name: "response without choices", status: http.StatusOK, body: `{"choices":[]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer provider.Close()

			_, err := New("key", "model", WithBaseURL(provider.URL)).Complete(context.Background(), "s", nil)
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
