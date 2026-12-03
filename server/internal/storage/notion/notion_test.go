package notion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage/storagetest"
)

const (
	token      = "secret_test_token"
	databaseID = "0123456789abcdef0123456789abcdef"
)

// fakeNotion is a small stand-in for the Notion API: the endpoints this adapter uses, and the
// rules that make real requests fail (versions, property types, text and array limits). It is
// the only thing the adapter is tested against: there is no Notion workspace in the tests.
type fakeNotion struct {
	t      *testing.T
	mu     sync.Mutex
	schema map[string]string // column name -> type
	pages  []map[string]map[string]any
	ids    []string
	calls  []string
	// failures is a queue of statuses to answer before behaving normally.
	failures   []int
	retryAfter string
}

func defaultSchema() map[string]string {
	schema := map[string]string{"Name": "title"}
	for name, kind := range columns {
		schema[name] = kind
	}
	return schema
}

func newFake(t *testing.T) (*fakeNotion, *ReportStore) {
	t.Helper()
	fake := &fakeNotion{t: t, schema: defaultSchema()}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	store, err := NewReportStore(Options{
		Token: token, DatabaseID: databaseID, BaseURL: server.URL, MinGap: -1,
		Sleep: func(context.Context, time.Duration) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	return fake, store
}

func (f *fakeNotion) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)
	if r.Header.Get("Authorization") != "Bearer "+token {
		f.fail(w, http.StatusUnauthorized, "unauthorized", "API token is invalid.")
		return
	}
	if r.Header.Get("Notion-Version") != apiVersion {
		f.fail(w, http.StatusBadRequest, "invalid_request", "wrong Notion-Version")
		return
	}
	if len(f.failures) > 0 {
		status := f.failures[0]
		f.failures = f.failures[1:]
		if f.retryAfter != "" {
			w.Header().Set("Retry-After", f.retryAfter)
		}
		f.fail(w, status, "rate_limited", "slow down")
		return
	}
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v1/databases/"+databaseID:
		properties := map[string]any{}
		for name, kind := range f.schema {
			properties[name] = map[string]any{"type": kind}
		}
		f.reply(w, map[string]any{"object": "database", "properties": properties})
	case r.Method == http.MethodPost && r.URL.Path == "/v1/pages":
		var body struct {
			Parent     map[string]string         `json:"parent"`
			Properties map[string]map[string]any `json:"properties"`
		}
		f.decode(r, &body)
		if body.Parent["database_id"] != databaseID {
			f.fail(w, http.StatusNotFound, "object_not_found", "database not found")
			return
		}
		if !f.valid(w, body.Properties) {
			return
		}
		f.pages = append(f.pages, body.Properties)
		f.ids = append(f.ids, fmt.Sprintf("page-%03d", len(f.pages)))
		f.reply(w, map[string]any{"object": "page"})
	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v1/pages/"):
		var body struct {
			Properties map[string]map[string]any `json:"properties"`
		}
		f.decode(r, &body)
		if !f.valid(w, body.Properties) {
			return
		}
		for i, id := range f.ids {
			if "/v1/pages/"+id == r.URL.Path {
				f.pages[i] = body.Properties
				f.reply(w, map[string]any{"object": "page"})
				return
			}
		}
		f.fail(w, http.StatusNotFound, "object_not_found", "page not found")
	case r.Method == http.MethodPost && r.URL.Path == "/v1/databases/"+databaseID+"/query":
		f.query(w, r)
	default:
		f.fail(w, http.StatusNotFound, "invalid_request_url", "unknown endpoint "+r.URL.Path)
	}
}

func (f *fakeNotion) decode(r *http.Request, into any) {
	f.t.Helper()
	if err := json.NewDecoder(r.Body).Decode(into); err != nil {
		f.t.Errorf("the adapter sent a body that is not JSON: %v", err)
	}
}

func (f *fakeNotion) reply(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func (f *fakeNotion) fail(w http.ResponseWriter, status int, code, message string) {
	w.WriteHeader(status)
	f.reply(w, map[string]any{"object": "error", "status": status, "code": code, "message": message})
}

// valid applies the rules of the real API to the properties of a page.
func (f *fakeNotion) valid(w http.ResponseWriter, properties map[string]map[string]any) bool {
	for name, value := range properties {
		kind, known := f.schema[name]
		if !known {
			f.fail(w, http.StatusBadRequest, "validation_error", name+" is not a property that exists.")
			return false
		}
		content, ok := value[kind]
		if !ok {
			f.fail(w, http.StatusBadRequest, "validation_error", name+" is expected to be "+kind+".")
			return false
		}
		if kind == "title" || kind == "rich_text" {
			parts, _ := content.([]any)
			if len(parts) > 100 {
				f.fail(w, http.StatusBadRequest, "validation_error", name+" has more than 100 elements.")
				return false
			}
			for _, part := range parts {
				text := part.(map[string]any)["text"].(map[string]any)["content"].(string)
				if utf8.RuneCountInString(text) > 2000 {
					f.fail(w, http.StatusBadRequest, "validation_error", name+" content is longer than 2000 characters.")
					return false
				}
			}
		}
		if kind == "select" && content != nil {
			if option, _ := content.(map[string]any); option["name"] == "" {
				f.fail(w, http.StatusBadRequest, "validation_error", name+" select name is empty.")
				return false
			}
		}
	}
	return true
}

func (f *fakeNotion) query(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Filter *struct {
			Property string            `json:"property"`
			Title    map[string]string `json:"title"`
			RichText map[string]string `json:"rich_text"`
		} `json:"filter"`
		Sorts       []map[string]string `json:"sorts"`
		StartCursor string              `json:"start_cursor"`
		PageSize    int                 `json:"page_size"`
	}
	f.decode(r, &body)
	if body.PageSize < 1 || body.PageSize > 100 {
		f.fail(w, http.StatusBadRequest, "validation_error", "page_size must be between 1 and 100")
		return
	}
	var matches []int
	for i, page := range f.pages {
		if body.Filter != nil {
			want, kind := body.Filter.Title["equals"], "title"
			if body.Filter.RichText != nil {
				want, kind = body.Filter.RichText["equals"], "rich_text"
			}
			if f.schema[body.Filter.Property] != kind || plain(page[body.Filter.Property][kind]) != want {
				continue
			}
		}
		matches = append(matches, i)
	}
	start := 0
	if body.StartCursor != "" {
		start, _ = strconv.Atoi(body.StartCursor)
	}
	end := min(start+body.PageSize, len(matches))
	results := []any{}
	for _, i := range matches[start:end] {
		properties := map[string]any{}
		for name, value := range f.pages[i] {
			properties[name] = f.withPlainText(value)
		}
		results = append(results, map[string]any{"object": "page", "id": f.ids[i], "properties": properties})
	}
	response := map[string]any{"object": "list", "results": results, "has_more": end < len(matches)}
	if end < len(matches) {
		response["next_cursor"] = strconv.Itoa(end)
	}
	f.reply(w, response)
}

// plain joins the text of a title or rich text value.
func plain(value any) string {
	var out strings.Builder
	parts, _ := value.([]any)
	for _, part := range parts {
		out.WriteString(part.(map[string]any)["text"].(map[string]any)["content"].(string))
	}
	return out.String()
}

// withPlainText adds plain_text to rich text parts, the way the real API answers.
func (f *fakeNotion) withPlainText(value map[string]any) map[string]any {
	out := map[string]any{}
	for kind, content := range value {
		if parts, ok := content.([]any); ok {
			answered := make([]any, len(parts))
			for i, part := range parts {
				text := part.(map[string]any)["text"].(map[string]any)["content"]
				answered[i] = map[string]any{"type": "text", "text": map[string]any{"content": text}, "plain_text": text}
			}
			out[kind] = answered
			continue
		}
		out[kind] = content
	}
	return out
}

func TestNotionStoreFollowsTheReportContract(t *testing.T) {
	storagetest.RunReportStore(t, func(t *testing.T) feedback.ReportStore {
		_, store := newFake(t)
		return store
	})
}

func TestACorrectDatabasePassesTheCheckEvenWithAnotherTitleName(t *testing.T) {
	fake, store := newFake(t)
	delete(fake.schema, "Name")
	fake.schema["Conversación"] = "title"
	if err := store.Check(context.Background()); err != nil {
		t.Fatalf("the title column can have any name: %v", err)
	}
}

func TestCheckListsEveryProblemOfTheDatabaseAtOnce(t *testing.T) {
	fake, store := newFake(t)
	delete(fake.schema, "Data")
	fake.schema["Satisfaction"] = "rich_text"
	err := store.Check(context.Background())
	if err == nil {
		t.Fatal("a database without the expected columns must be refused")
	}
	for _, want := range []string{`"Data"`, `"Satisfaction"`, "number", "README"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error should mention %s, got: %v", want, err)
		}
	}
}

func TestLongReportsAreSplitInsideNotionsLimits(t *testing.T) {
	_, store := newFake(t) // the fake refuses texts over 2000 characters and arrays over 100 elements
	long := strings.Repeat("ritmo 😀 ", 600)
	r := feedback.Report{ConversationID: "c-1", CourseID: "go", Summary: long,
		PainPoints: []feedback.Item{{Text: long, Topic: feedback.TopicPacing}}}
	if err := store.Save(context.Background(), r); err != nil {
		t.Fatalf("a long report must still be saved: %v", err)
	}
	got, err := store.List(context.Background(), "")
	if err != nil || len(got) != 1 || got[0].Summary != long || got[0].PainPoints[0].Text != long {
		t.Fatalf("the long text must come back whole, err = %v", err)
	}
}

func TestAReportTooBigForNotionIsRefusedNotTruncated(t *testing.T) {
	_, store := newFake(t)
	huge := strings.Repeat("x", chunkRunes*maxChunks+1)
	if err := store.Save(context.Background(), feedback.Report{ConversationID: "c-1", Summary: huge}); err == nil {
		t.Fatal("a report that does not fit must be an error, never saved cut")
	}
}

func TestListPagesThroughEveryResult(t *testing.T) {
	fake, store := newFake(t)
	store.opts.PageSize = 3
	for i := range 8 {
		if err := store.Save(context.Background(), feedback.Report{ConversationID: fmt.Sprintf("c-%d", i), CourseID: "go"}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := store.List(context.Background(), "go")
	if err != nil || len(got) != 8 || got[0].ConversationID != "c-0" || got[7].ConversationID != "c-7" {
		t.Fatalf("got %d reports, err = %v", len(got), err)
	}
	queries := 0
	for _, call := range fake.calls {
		if strings.HasSuffix(call, "/query") {
			queries++
		}
	}
	if queries < 3 {
		t.Errorf("with 8 results and pages of 3 the adapter must follow the cursor, it made %d queries", queries)
	}
}

func TestSavingAConversationAgainUpdatesItsPageInsteadOfAddingOne(t *testing.T) {
	fake, store := newFake(t)
	for _, summary := range []string{"uno", "dos"} {
		if err := store.Save(context.Background(), feedback.Report{ConversationID: "c-1", Summary: summary}); err != nil {
			t.Fatal(err)
		}
	}
	if len(fake.pages) != 1 {
		t.Fatalf("one conversation must be one page, got %d", len(fake.pages))
	}
	patched := false
	for _, call := range fake.calls {
		patched = patched || strings.HasPrefix(call, "PATCH /v1/pages/")
	}
	if !patched {
		t.Error("the second save should update the page")
	}
}

func TestTemporaryFailuresAreRetriedAndRetryAfterIsHonoured(t *testing.T) {
	fake, store := newFake(t)
	var waits []time.Duration
	store.opts.Sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }
	fake.failures = []int{http.StatusTooManyRequests, http.StatusServiceUnavailable}
	fake.retryAfter = "2"
	if err := store.Save(context.Background(), feedback.Report{ConversationID: "c-1"}); err != nil {
		t.Fatalf("a rate limit that passes must not lose the report: %v", err)
	}
	if len(waits) < 2 || waits[0] != 2*time.Second {
		t.Errorf("the adapter must wait what Retry-After says (2s), waits = %v", waits)
	}
}

func TestItGivesUpAfterTheAttemptsAndSaysWhy(t *testing.T) {
	fake, store := newFake(t)
	fake.failures = []int{500, 500, 500, 500, 500, 500}
	err := store.Save(context.Background(), feedback.Report{ConversationID: "c-1", Summary: "texto privado del alumno"})
	if err == nil {
		t.Fatal("a Notion that keeps failing must be an error")
	}
	for _, leak := range []string{token, "texto privado del alumno"} {
		if strings.Contains(err.Error(), leak) {
			t.Fatalf("the error must not carry %q: %v", leak, err)
		}
	}
	if !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "rate_limited") {
		t.Errorf("the error should say what Notion answered: %v", err)
	}
}

func TestAnInvalidTokenIsNotRetried(t *testing.T) {
	fake, _ := newFake(t)
	server := httptest.NewServer(fake)
	defer server.Close()
	store, _ := NewReportStore(Options{Token: "wrong", DatabaseID: databaseID, BaseURL: server.URL, MinGap: -1,
		Sleep: func(context.Context, time.Duration) error { return nil }})
	if err := store.Check(context.Background()); err == nil {
		t.Fatal("a wrong token must be refused")
	}
	if len(fake.calls) != 1 {
		t.Errorf("a 401 will not get better: it must not be retried, calls = %v", fake.calls)
	}
}

func TestNeedsATokenAndADatabase(t *testing.T) {
	if _, err := NewReportStore(Options{DatabaseID: databaseID}); err == nil {
		t.Error("a missing token must be refused")
	}
	if _, err := NewReportStore(Options{Token: token}); err == nil {
		t.Error("a missing database id must be refused")
	}
}
