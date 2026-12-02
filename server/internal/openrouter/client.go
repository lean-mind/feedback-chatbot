// Package openrouter adapts the OpenRouter chat completions API to the feedback.LanguageModel port.
package openrouter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/leanmind/sirvi-feedback/internal/feedback"
)

const defaultBaseURL = "https://openrouter.ai/api/v1"

type Client struct {
	apiKey  string
	model   string
	baseURL string
	http    *http.Client
}

type Option func(*Client)

// WithBaseURL points the client to another OpenAI-compatible endpoint (used by tests).
func WithBaseURL(url string) Option { return func(c *Client) { c.baseURL = url } }

func New(apiKey, model string, options ...Option) *Client {
	client := &Client{
		apiKey:  apiKey,
		model:   model,
		baseURL: defaultBaseURL,
		http:    &http.Client{Timeout: 60 * time.Second},
	}
	for _, option := range options {
		option(client)
	}
	return client
}

type completionRequest struct {
	Model          string             `json:"model"`
	Temperature    float64            `json:"temperature"`
	ResponseFormat map[string]string  `json:"response_format"`
	Messages       []feedback.Message `json:"messages"`
}

type completionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (c *Client) Complete(ctx context.Context, systemPrompt string, messages []feedback.Message) (string, error) {
	body, err := json.Marshal(completionRequest{
		Model:          c.model,
		Temperature:    0.7,
		ResponseFormat: map[string]string{"type": "json_object"},
		Messages:       append([]feedback.Message{{Role: "system", Content: systemPrompt}}, messages...),
	})
	if err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Title", "Sirvi feedback")

	response, err := c.http.Do(request)
	if err != nil {
		return "", fmt.Errorf("call openrouter: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, 512))
		return "", fmt.Errorf("openrouter returned %d: %s", response.StatusCode, detail)
	}

	var completion completionResponse
	if err := json.NewDecoder(response.Body).Decode(&completion); err != nil {
		return "", fmt.Errorf("decode openrouter response: %w", err)
	}
	if len(completion.Choices) == 0 {
		return "", fmt.Errorf("openrouter returned no choices")
	}
	return completion.Choices[0].Message.Content, nil
}
