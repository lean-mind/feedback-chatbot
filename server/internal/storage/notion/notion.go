// Package notion keeps feedback reports in a Notion database, through the Notion REST API with
// net/http only. Each report is one page: readable columns for people, plus a `Data` column with
// the whole report as JSON, which is what reading trusts.
//
// It pins Notion-Version 2022-06-28, the version whose database endpoints (query by database id,
// create a page under a database) this code uses.
package notion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

const (
	apiVersion = "2022-06-28"
	// Notion limits a rich text object to 2000 characters and an array to 100 elements. Chunks of
	// 1000 runes stay under the first even for text made of emoji (two UTF-16 units each).
	chunkRunes = 1000
	maxChunks  = 100
)

// Options configure a store. Token and DatabaseID are required.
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
	Sleep    func(ctx context.Context, d time.Duration) error
	PageSize int
}

// ReportStore implements feedback.ReportStore on a Notion database.
type ReportStore struct {
	opts Options
	mu   sync.Mutex // one request at a time: Notion rate limits, and it keeps the upsert simple
	last time.Time

	schema *schema
}

// schema is what the database looks like, learned once.
type schema struct{ title string }

func NewReportStore(opts Options) (*ReportStore, error) {
	if strings.TrimSpace(opts.Token) == "" || strings.TrimSpace(opts.DatabaseID) == "" {
		return nil, errors.New("notion needs a token and a database id")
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
	if opts.PageSize <= 0 || opts.PageSize > 100 {
		opts.PageSize = 100
	}
	return &ReportStore{opts: opts}, nil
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

// Columns every report page uses besides the title. The title column may have any name.
var columns = map[string]string{
	"Course ID": "rich_text", "Course": "rich_text", "Received at": "date", "Moment": "select",
	"Module": "rich_text", "Experience level": "select", "Sentiment": "select",
	"Satisfaction": "number", "Summary": "rich_text", "Expectations": "rich_text",
	"Concerns": "rich_text", "Highlights": "rich_text", "Pain points": "rich_text",
	"Suggestions": "rich_text", "Data": "rich_text",
}

// Columns returns the columns (name and Notion type) a database needs besides its title column.
func Columns() map[string]string {
	copied := make(map[string]string, len(columns))
	for name, kind := range columns {
		copied[name] = kind
	}
	return copied
}

// Check reads the database and verifies it has the columns this adapter writes, so a wrong setup
// stops the server at start instead of failing the first student that finishes a conversation.
func (s *ReportStore) Check(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ensureSchema(ctx)
}

func (s *ReportStore) ensureSchema(ctx context.Context) error {
	if s.schema != nil {
		return nil
	}
	var database struct {
		Properties map[string]struct {
			Type string `json:"type"`
		} `json:"properties"`
	}
	if err := s.do(ctx, http.MethodGet, "/v1/databases/"+s.opts.DatabaseID, nil, &database); err != nil {
		return fmt.Errorf("read the notion database: %w", err)
	}
	var problems []string
	title := ""
	for name, property := range database.Properties {
		if property.Type == "title" {
			title = name
		}
	}
	if title == "" {
		problems = append(problems, "a title column")
	}
	for name, want := range columns {
		switch got := database.Properties[name].Type; {
		case got == "":
			problems = append(problems, fmt.Sprintf("column %q (%s) is missing", name, want))
		case got != want:
			problems = append(problems, fmt.Sprintf("column %q must be %s, it is %s", name, want, got))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("the notion database does not have the expected columns: %s (see the README, section Notion)", strings.Join(sorted(problems), "; "))
	}
	s.schema = &schema{title: title}
	return nil
}

func sorted(values []string) []string {
	out := append([]string(nil), values...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func (s *ReportStore) Save(ctx context.Context, report feedback.Report) error {
	data, err := json.Marshal(report)
	if err != nil {
		return err
	}
	chunks := chunk(string(data))
	if len(chunks) > maxChunks {
		return fmt.Errorf("report %d characters long does not fit in a notion property", len(data))
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureSchema(ctx); err != nil {
		return err
	}
	properties := s.properties(report, chunks)

	// The same conversation saved again replaces its page.
	if report.ConversationID != "" {
		id, err := s.findPage(ctx, report.ConversationID)
		if err != nil {
			return err
		}
		if id != "" {
			return s.do(ctx, http.MethodPatch, "/v1/pages/"+id, map[string]any{"properties": properties}, nil)
		}
	}
	body := map[string]any{"parent": map[string]any{"database_id": s.opts.DatabaseID}, "properties": properties}
	return s.do(ctx, http.MethodPost, "/v1/pages", body, nil)
}

func (s *ReportStore) findPage(ctx context.Context, conversationID string) (string, error) {
	var found struct {
		Results []struct {
			ID string `json:"id"`
		} `json:"results"`
	}
	body := map[string]any{
		"filter":    map[string]any{"property": s.schema.title, "title": map[string]any{"equals": conversationID}},
		"page_size": 1,
	}
	if err := s.do(ctx, http.MethodPost, "/v1/databases/"+s.opts.DatabaseID+"/query", body, &found); err != nil {
		return "", err
	}
	if len(found.Results) == 0 {
		return "", nil
	}
	return found.Results[0].ID, nil
}

func (s *ReportStore) properties(report feedback.Report, data []string) map[string]any {
	title := report.ConversationID
	if title == "" {
		title = "(no conversation id)"
	}
	module := report.ModuleName
	if module == "" {
		module = report.ModuleID
	}
	received := any(nil)
	if !report.ReceivedAt.IsZero() {
		received = map[string]any{"start": report.ReceivedAt.UTC().Format(time.RFC3339)}
	}
	satisfaction := any(nil)
	if report.Satisfaction != nil {
		satisfaction = *report.Satisfaction
	}
	return map[string]any{
		s.schema.title:     map[string]any{"title": text(title)},
		"Course ID":        map[string]any{"rich_text": text(report.CourseID)},
		"Course":           map[string]any{"rich_text": text(report.CourseName)},
		"Received at":      map[string]any{"date": received},
		"Moment":           map[string]any{"select": option(string(report.Moment))},
		"Module":           map[string]any{"rich_text": text(module)},
		"Experience level": map[string]any{"select": option(report.ExperienceLevel)},
		"Sentiment":        map[string]any{"select": option(report.Sentiment)},
		"Satisfaction":     map[string]any{"number": satisfaction},
		"Summary":          map[string]any{"rich_text": text(report.Summary)},
		"Expectations":     map[string]any{"rich_text": text(itemsText(report.Expectations))},
		"Concerns":         map[string]any{"rich_text": text(itemsText(report.Concerns))},
		"Highlights":       map[string]any{"rich_text": text(itemsText(report.Highlights))},
		"Pain points":      map[string]any{"rich_text": text(itemsText(report.PainPoints))},
		"Suggestions":      map[string]any{"rich_text": text(itemsText(report.Suggestions))},
		"Data":             map[string]any{"rich_text": richText(data)},
	}
}

func (s *ReportStore) List(ctx context.Context, courseID string) ([]feedback.Report, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureSchema(ctx); err != nil {
		return nil, err
	}
	reports := []feedback.Report{}
	position := map[string]int{}
	cursor := ""
	for {
		body := map[string]any{
			"page_size": s.opts.PageSize,
			"sorts":     []any{map[string]any{"timestamp": "created_time", "direction": "ascending"}},
		}
		if courseID != "" {
			body["filter"] = map[string]any{"property": "Course ID", "rich_text": map[string]any{"equals": courseID}}
		}
		if cursor != "" {
			body["start_cursor"] = cursor
		}
		var page struct {
			Results []struct {
				ID         string `json:"id"`
				Properties map[string]struct {
					RichText []struct {
						PlainText string `json:"plain_text"`
					} `json:"rich_text"`
				} `json:"properties"`
			} `json:"results"`
			HasMore    bool   `json:"has_more"`
			NextCursor string `json:"next_cursor"`
		}
		if err := s.do(ctx, http.MethodPost, "/v1/databases/"+s.opts.DatabaseID+"/query", body, &page); err != nil {
			return nil, err
		}
		for _, result := range page.Results {
			var data strings.Builder
			for _, part := range result.Properties["Data"].RichText {
				data.WriteString(part.PlainText)
			}
			var report feedback.Report
			if json.Unmarshal([]byte(data.String()), &report) != nil {
				slog.Warn("skipping a notion page that holds no report", "page", result.ID)
				continue
			}
			if courseID != "" && report.CourseID != courseID {
				continue
			}
			if index, seen := position[report.ConversationID]; seen && report.ConversationID != "" {
				reports[index] = report
				continue
			}
			position[report.ConversationID] = len(reports)
			reports = append(reports, report)
		}
		if !page.HasMore || page.NextCursor == "" {
			return reports, nil
		}
		cursor = page.NextCursor
	}
}

// do sends one request, retrying what Notion says is temporary (429, 529, 5xx) and honouring
// Retry-After. The caller holds the lock.
func (s *ReportStore) do(ctx context.Context, method, path string, body, out any) error {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	var failure error
	for attempt := 1; attempt <= s.opts.Attempts; attempt++ {
		if wait := s.opts.MinGap - time.Since(s.last); wait > 0 {
			if err := s.opts.Sleep(ctx, wait); err != nil {
				return err
			}
		}
		request, err := http.NewRequestWithContext(ctx, method, s.opts.BaseURL+path, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		request.Header.Set("Authorization", "Bearer "+s.opts.Token)
		request.Header.Set("Notion-Version", apiVersion)
		request.Header.Set("Content-Type", "application/json")
		response, err := s.opts.HTTPClient.Do(request)
		s.last = time.Now()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			failure = fmt.Errorf("call notion: %w", err)
			if err := s.opts.Sleep(ctx, backoff(attempt)); err != nil {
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
		if attempt < s.opts.Attempts {
			if err := s.opts.Sleep(ctx, wait); err != nil {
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

func option(value string) any {
	if value == "" {
		return nil
	}
	return map[string]any{"name": value}
}

func itemsText(items []feedback.Item) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = string(item.Topic) + ": " + item.Text
	}
	return strings.Join(parts, "\n")
}
