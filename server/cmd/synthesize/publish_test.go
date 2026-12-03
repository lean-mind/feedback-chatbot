package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/fakellm"
	"github.com/lean-mind/feedback-chatbot/server/internal/seed"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage/notion"
)

// model serves the fake language model and counts how many times it was asked.
func model(t *testing.T, status int) (url string, asked *atomic.Int32) {
	t.Helper()
	asked = &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if status != http.StatusOK {
			http.Error(w, "down", status)
			return
		}
		fakellm.Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return server.URL, asked
}

// sampleData is a data folder with the made-up feedback of three courses.
func sampleData(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	if _, err := seed.Populate(context.Background(), dir, time.Now(), 1); err != nil {
		t.Fatal(err)
	}
	return dir
}

func synthesize(t *testing.T, input string, interactive bool, env map[string]string, args ...string) (string, int, error) {
	t.Helper()
	var out strings.Builder
	code, err := execute(context.Background(), args, terminal{
		in: strings.NewReader(input), out: &out, errOut: &out, interactive: interactive,
		getenv: func(key string) string { return env[key] },
	})
	return out.String(), code, err
}

func TestWithoutATerminalItWritesTheDashboardAsBefore(t *testing.T) {
	url, _ := model(t, http.StatusOK)
	dir := sampleData(t)
	out, code, err := synthesize(t, "", false, map[string]string{"LLM_API_KEY": "k", "LLM_BASE_URL": url}, "-data", dir)
	if err != nil || code != 0 {
		t.Fatalf("code = %d, err = %v\n%s", code, err, out)
	}
	for _, file := range []string{"insights.json", "dashboard.html"} {
		if _, err := os.Stat(filepath.Join(dir, "exports", file)); err != nil {
			t.Errorf("%s must be written: %v", file, err)
		}
	}
	if strings.Contains(out, "Choose") || !strings.Contains(out, "(3 courses, 36 reports)") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestOnATerminalItAsksWhereToPublish(t *testing.T) {
	url, _ := model(t, http.StatusOK)
	dir := sampleData(t)
	out, code, err := synthesize(t, "1\n", true, map[string]string{"LLM_API_KEY": "k", "LLM_BASE_URL": url}, "-data", dir)
	if err != nil || code != 0 {
		t.Fatalf("code = %d, err = %v\n%s", code, err, out)
	}
	for _, want := range []string{"Where do you want to publish the synthesis?", "dashboard.html", "Notion"} {
		if !strings.Contains(out, want) {
			t.Errorf("the question must show %q:\n%s", want, out)
		}
	}
}

func TestANotionSetupThatIsIncompleteStopsBeforeTheModelIsAsked(t *testing.T) {
	url, asked := model(t, http.StatusOK)
	dir := sampleData(t)
	_, code, err := synthesize(t, "", false, map[string]string{"LLM_API_KEY": "k", "LLM_BASE_URL": url}, "-data", dir, "-to", "notion")
	if err == nil || code != exitFailed || !strings.Contains(err.Error(), "NOTION_COURSES_DATABASE_ID") || !strings.Contains(err.Error(), "NOTION_TOKEN") {
		t.Fatalf("want every missing variable named, got code %d, err %v", code, err)
	}
	if asked.Load() != 0 {
		t.Errorf("the model costs money: it must not be asked when the destination is not ready, was asked %d times", asked.Load())
	}
	if _, err := os.Stat(filepath.Join(dir, "exports")); err == nil {
		t.Error("nothing may be written")
	}
}

// notionServer answers like a courses database where every course has a page.
func notionServer(t *testing.T, created *atomic.Int32) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/databases/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"properties": map[string]any{"Course ID": map[string]any{"type": "rich_text"}}})
		case strings.HasSuffix(r.URL.Path, "/query"):
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []any{map[string]any{"id": "course-page"}}, "has_more": false})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/children"):
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []any{}, "has_more": false})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/pages":
			created.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "feedback-page"})
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(server.Close)
	_ = notion.Columns
	return server
}

func TestPublishingToNotionWritesAFeedbackPageForEveryCourseAndNoDashboard(t *testing.T) {
	url, _ := model(t, http.StatusOK)
	var created atomic.Int32
	notionURL := notionServer(t, &created).URL
	dir := sampleData(t)
	env := map[string]string{
		"LLM_API_KEY": "k", "LLM_BASE_URL": url, "NOTION_TOKEN": "t",
		"NOTION_COURSES_DATABASE_ID": strings.Repeat("a", 32), "NOTION_API_URL": notionURL,
	}
	out, code, err := synthesize(t, "", false, env, "-data", dir, "-to", "notion")
	if err != nil || code != 0 {
		t.Fatalf("code = %d, err = %v\n%s", code, err, out)
	}
	if created.Load() != 3 || strings.Count(out, "Published ") != 3 {
		t.Errorf("3 courses must get a page, created %d:\n%s", created.Load(), out)
	}
	if _, err := os.Stat(filepath.Join(dir, "exports", "dashboard.html")); err == nil {
		t.Error("publishing to Notion must not also write the dashboard")
	}
}

func TestChoosingNotionOnATerminal(t *testing.T) {
	url, asked := model(t, http.StatusOK)
	_, code, err := synthesize(t, "2\n", true, map[string]string{"LLM_API_KEY": "k", "LLM_BASE_URL": url}, "-data", sampleData(t))
	if err == nil || code != exitFailed || !strings.Contains(err.Error(), "NOTION_TOKEN") || asked.Load() != 0 {
		t.Fatalf("choosing Notion without a setup must say what is missing before the model is asked: code %d err %v asked %d", code, err, asked.Load())
	}
}

func TestAFailingModelPublishesNothingAnywhere(t *testing.T) {
	url, _ := model(t, http.StatusInternalServerError)
	var created atomic.Int32
	notionURL := notionServer(t, &created).URL
	dir := sampleData(t)
	env := map[string]string{
		"LLM_API_KEY": "k", "LLM_BASE_URL": url, "NOTION_TOKEN": "t",
		"NOTION_COURSES_DATABASE_ID": strings.Repeat("a", 32), "NOTION_API_URL": notionURL,
	}
	_, code, err := synthesize(t, "", false, env, "-data", dir, "-to", "notion")
	if err == nil || code != exitFailed {
		t.Fatalf("a model that is down is a failure, got code %d err %v", code, err)
	}
	if created.Load() != 0 {
		t.Errorf("a broken key must never overwrite good pages, %d were created", created.Load())
	}
}

func TestAnUnknownDestinationIsRefused(t *testing.T) {
	if _, code, err := synthesize(t, "", false, map[string]string{"LLM_API_KEY": "k"}, "-data", sampleData(t), "-to", "slack"); err == nil || code != exitFailed {
		t.Fatalf("got code %d err %v", code, err)
	}
}
