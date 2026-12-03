package notion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	apiVersion = "2022-06-28"
	// Notion limits a rich text object to 2000 characters. Chunks of 1000 runes stay under it even
	// for text made of emoji (two UTF-16 units each).
	chunkRunes = 1000
)

// Options configure the Notion adapter. Token and DatabaseID (the courses database) are required.
type Options struct {
	Token      string
	DatabaseID string
	// BaseURL defaults to https://api.notion.com; tests and proxies can change it.
	BaseURL    string
	HTTPClient *http.Client
	// Attempts is how many times a request is tried when Notion answers 429, 529 or a 5xx.
	Attempts int
	// MinGap spaces requests so a burst does not use the budget of about 3 requests per second.
	MinGap time.Duration
	// Sleep waits between attempts; tests replace it.
	Sleep func(ctx context.Context, d time.Duration) error
}

// client talks to the Notion API one request at a time, spacing the requests and retrying what
// Notion says is temporary. The report store and the course publisher share it.
type client struct {
	opts Options
	mu   sync.Mutex // one request at a time: Notion rate limits, and it keeps the callers simple
	last time.Time
}

func newClient(opts Options) (*client, error) {
	if strings.TrimSpace(opts.Token) == "" {
		return nil, errors.New("notion needs a token")
	}
	if opts.BaseURL == "" {
		opts.BaseURL = "https://api.notion.com"
	}
	opts.BaseURL = strings.TrimRight(opts.BaseURL, "/")
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{Timeout: 15 * time.Second}
	}
	if opts.Attempts <= 0 {
		opts.Attempts = 4
	}
	if opts.MinGap == 0 {
		opts.MinGap = 350 * time.Millisecond
	}
	if opts.Sleep == nil {
		opts.Sleep = sleep
	}
	return &client{opts: opts}, nil
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// do sends one request, retrying what Notion says is temporary (429, 529, 5xx) and honouring
// Retry-After. The caller holds the lock.
func (c *client) do(ctx context.Context, method, path string, body, out any) error {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	var failure error
	for attempt := 1; attempt <= c.opts.Attempts; attempt++ {
		if wait := c.opts.MinGap - time.Since(c.last); wait > 0 {
			if err := c.opts.Sleep(ctx, wait); err != nil {
				return err
			}
		}
		request, err := http.NewRequestWithContext(ctx, method, c.opts.BaseURL+path, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		request.Header.Set("Authorization", "Bearer "+c.opts.Token)
		request.Header.Set("Notion-Version", apiVersion)
		request.Header.Set("Content-Type", "application/json")
		response, err := c.opts.HTTPClient.Do(request)
		c.last = time.Now()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			failure = fmt.Errorf("call notion: %w", err)
			if err := c.opts.Sleep(ctx, backoff(attempt)); err != nil {
				return err
			}
			continue
		}
		raw, _ := io.ReadAll(io.LimitReader(response.Body, 8<<20))
		response.Body.Close()
		if response.StatusCode/100 == 2 {
			if out == nil {
				return nil
			}
			return json.Unmarshal(raw, out)
		}
		failure = apiError(response.StatusCode, raw)
		if !retryable(response.StatusCode) {
			return failure
		}
		wait := backoff(attempt)
		if seconds, err := strconv.Atoi(response.Header.Get("Retry-After")); err == nil && seconds >= 0 {
			wait = min(time.Duration(seconds)*time.Second, 10*time.Second)
		}
		if attempt < c.opts.Attempts {
			if err := c.opts.Sleep(ctx, wait); err != nil {
				return err
			}
		}
	}
	return failure
}

func retryable(status int) bool {
	return status == http.StatusTooManyRequests || status == 529 || status >= 500
}

func backoff(attempt int) time.Duration {
	return time.Duration(1<<(attempt-1)) * 500 * time.Millisecond
}

// apiError names what Notion said (its code and message) and never echoes the request, which
// holds student text.
func apiError(status int, raw []byte) error {
	var body struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(raw, &body)
	message := body.Message
	if len(message) > 200 {
		message = message[:200]
	}
	return fmt.Errorf("notion answered %d (%s): %s", status, body.Code, message)
}

func text(value string) []any {
	if value == "" {
		return []any{}
	}
	return richText(chunk(value))
}

func richText(chunks []string) []any {
	parts := make([]any, len(chunks))
	for i, part := range chunks {
		parts[i] = map[string]any{"type": "text", "text": map[string]any{"content": part}}
	}
	return parts
}

// chunk splits text into pieces that fit in one rich text object each.
func chunk(value string) []string {
	runes := []rune(value)
	var parts []string
	for len(runes) > chunkRunes {
		parts = append(parts, string(runes[:chunkRunes]))
		runes = runes[chunkRunes:]
	}
	return append(parts, string(runes))
}
