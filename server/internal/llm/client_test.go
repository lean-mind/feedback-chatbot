package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lean-mind/chatbot-feedback/server/internal/feedback"
)

type capturedRequest struct {
	path  string
	auth  string
	title string
	body  map[string]any
}

func fakeProvider(t *testing.T, status int, response string) (*httptest.Server, *capturedRequest) {
	t.Helper()
	captured := &capturedRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.path = r.URL.Path
		captured.auth = r.Header.Get("Authorization")
		captured.title = r.Header.Get("X-Title")
		if err := json.NewDecoder(r.Body).Decode(&captured.body); err != nil {
			t.Error(err)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	return server, captured
}

const okResponse = `{"choices":[{"message":{"content":"{\"reply\":\"Hola\"}"}}]}`

func TestCompleteWithDeepSeek(t *testing.T) {
	server, got := fakeProvider(t, http.StatusOK, okResponse)
	provider := DeepSeek
	provider.BaseURL = server.URL

	content, err := New(provider, "secret-key", "").Complete(context.Background(), "system prompt",
		[]feedback.Message{{Role: "user", Content: "hola"}})

	if err != nil {
		t.Fatal(err)
	}
	if content != `{"reply":"Hola"}` {
		t.Fatalf("content = %q", content)
	}
	if got.path != "/chat/completions" || got.auth != "Bearer secret-key" {
		t.Fatalf("path = %q auth = %q", got.path, got.auth)
	}
	if got.body["model"] != "deepseek-flash" {
		t.Fatalf("model = %v, want the DeepSeek default", got.body["model"])
	}
	if thinking, _ := got.body["thinking"].(map[string]any); thinking["type"] != "disabled" {
		t.Fatalf("thinking = %v, want disabled", got.body["thinking"])
	}
	if format, _ := got.body["response_format"].(map[string]any); format["type"] != "json_object" {
		t.Fatalf("response_format = %v", got.body["response_format"])
	}
	messages, _ := got.body["messages"].([]any)
	if len(messages) != 2 {
		t.Fatalf("messages = %v", messages)
	}
	if first, _ := messages[0].(map[string]any); first["role"] != "system" || first["content"] != "system prompt" {
		t.Fatalf("first message = %v", first)
	}
}

func TestCompleteWithOpenRouterAndCustomModel(t *testing.T) {
	server, got := fakeProvider(t, http.StatusOK, okResponse)
	provider := OpenRouter
	provider.BaseURL = server.URL

	if _, err := New(provider, "key", "deepseek/deepseek-chat").Complete(context.Background(), "s", nil); err != nil {
		t.Fatal(err)
	}
	if got.body["model"] != "deepseek/deepseek-chat" || got.title != "Sirvi feedback" {
		t.Fatalf("model = %v title = %q", got.body["model"], got.title)
	}
	if _, sent := got.body["thinking"]; sent {
		t.Fatal("DeepSeek-only options must not reach OpenRouter")
	}
}

func TestCompleteFailsOnProviderErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{name: "invalid key", status: http.StatusUnauthorized, body: `{"error":{"message":"Authentication Fails"}}`},
		{name: "insufficient balance", status: http.StatusPaymentRequired, body: `{"error":{"message":"Insufficient Balance"}}`},
		{name: "response without choices", status: http.StatusOK, body: `{"choices":[]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := fakeProvider(t, tt.status, tt.body)
			provider := DeepSeek
			provider.BaseURL = server.URL
			if _, err := New(provider, "key", "").Complete(context.Background(), "s", nil); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestProviderByName(t *testing.T) {
	for _, name := range []string{"deepseek", "openrouter"} {
		if provider, ok := ProviderByName(name); !ok || provider.Name != name {
			t.Errorf("ProviderByName(%q) = %+v, %v", name, provider, ok)
		}
	}
	if _, ok := ProviderByName("acme"); ok {
		t.Error("unknown provider must not resolve")
	}
}

func TestCompleteReportsBlankOrTruncatedOutputAsInvalid(t *testing.T) {
	tests := []struct {
		name       string
		response   string
		wantDetail string
	}{
		{
			name:       "blank content (JSON mode replaces invalid JSON with spaces)",
			response:   `{"choices":[{"finish_reason":"stop","message":{"content":"   "}}],"usage":{"completion_tokens":180}}`,
			wantDetail: "finish_reason=stop",
		},
		{
			name:       "truncated by max_tokens",
			response:   `{"choices":[{"finish_reason":"length","message":{"content":"{\"reply\":\"Ho"}}],"usage":{"completion_tokens":2048,"completion_tokens_details":{"reasoning_tokens":1900}}}`,
			wantDetail: "reasoning_tokens=1900",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := fakeProvider(t, http.StatusOK, tt.response)
			provider := DeepSeek
			provider.BaseURL = server.URL

			_, err := New(provider, "key", "").Complete(context.Background(), "s", nil)

			if !errors.Is(err, feedback.ErrInvalidModelOutput) {
				t.Fatalf("err = %v, want ErrInvalidModelOutput so the service retries", err)
			}
			if !strings.Contains(err.Error(), tt.wantDetail) {
				t.Fatalf("err = %q, want it to explain %q", err, tt.wantDetail)
			}
		})
	}
}
