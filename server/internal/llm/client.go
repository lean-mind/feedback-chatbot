// Package llm adapts OpenAI-compatible chat completion APIs (DeepSeek, OpenRouter) to the
// feedback.LanguageModel port.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

// Provider describes an OpenAI-compatible API and the options it needs.
type Provider struct {
	Name         string
	BaseURL      string
	DefaultModel string
	// ExtraBody holds provider-specific request fields.
	ExtraBody map[string]any
	// Headers holds provider-specific request headers.
	Headers map[string]string
}

var (
	// DeepSeek is the default provider. Thinking mode is on by default in its API; a short
	// conversational turn does not need it, and it only adds latency and cost.
	DeepSeek = Provider{
		Name:         "deepseek",
		BaseURL:      "https://api.deepseek.com",
		DefaultModel: "deepseek-flash",
		ExtraBody:    map[string]any{"thinking": map[string]string{"type": "disabled"}},
	}
	OpenRouter = Provider{
		Name:         "openrouter",
		BaseURL:      "https://openrouter.ai/api/v1",
		DefaultModel: "deepseek/deepseek-chat",
		Headers:      map[string]string{"X-Title": "Sirvi feedback"},
	}
)

func ProviderByName(name string) (Provider, bool) {
	for _, provider := range []Provider{DeepSeek, OpenRouter} {
		if provider.Name == name {
			return provider, true
		}
	}
	return Provider{}, false
}

type Client struct {
	provider Provider
	apiKey   string
	model    string
	http     *http.Client
}

// New builds a client for the provider. An empty model uses the provider default.
func New(provider Provider, apiKey, model string) *Client {
	if model == "" {
		model = provider.DefaultModel
	}
	return &Client{
		provider: provider,
		apiKey:   apiKey,
		model:    model,
		http:     &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *Client) Model() string { return c.model }

type completionResponse struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		CompletionTokens        int `json:"completion_tokens"`
		CompletionTokensDetails struct {
			ReasoningTokens int `json:"reasoning_tokens"`
		} `json:"completion_tokens_details"`
	} `json:"usage"`
}

func (c *Client) Complete(ctx context.Context, systemPrompt string, messages []feedback.Message) (string, error) {
	request := map[string]any{
		"model":           c.model,
		"temperature":     0.7,
		"max_tokens":      2048,
		"response_format": map[string]string{"type": "json_object"},
		"messages":        append([]feedback.Message{{Role: "system", Content: systemPrompt}}, messages...),
	}
	maps.Copy(request, c.provider.ExtraBody)
	body, err := json.Marshal(request)
	if err != nil {
		return "", err
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.provider.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpRequest.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpRequest.Header.Set("Content-Type", "application/json")
	for name, value := range c.provider.Headers {
		httpRequest.Header.Set(name, value)
	}

	response, err := c.http.Do(httpRequest)
	if err != nil {
		return "", fmt.Errorf("call %s: %w", c.provider.Name, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, 512))
		return "", fmt.Errorf("%s returned %d: %s", c.provider.Name, response.StatusCode, detail)
	}

	var completion completionResponse
	if err := json.NewDecoder(response.Body).Decode(&completion); err != nil {
		return "", fmt.Errorf("decode %s response: %w", c.provider.Name, err)
	}
	if len(completion.Choices) == 0 {
		return "", fmt.Errorf("%s returned no choices", c.provider.Name)
	}
	choice := completion.Choices[0]
	// Blank content means the JSON mode discarded invalid output; "length" means it was cut.
	// Both are worth a retry, and the details tell why it happened without logging content.
	if strings.TrimSpace(choice.Message.Content) == "" || choice.FinishReason == "length" {
		return "", fmt.Errorf("%w: %s gave unusable content (finish_reason=%s completion_tokens=%d reasoning_tokens=%d)",
			feedback.ErrInvalidModelOutput, c.provider.Name, choice.FinishReason,
			completion.Usage.CompletionTokens, completion.Usage.CompletionTokensDetails.ReasoningTokens)
	}
	return choice.Message.Content, nil
}
