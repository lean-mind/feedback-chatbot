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

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage/notion"
)

// seeded makes a data folder with 3 reports and 2 events, the source of every export below.
func seeded(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	store, _ := storage.NewJSONLStore(filepath.Join(dir, "reports.jsonl"))
	log, _ := storage.NewJSONLEventLog(filepath.Join(dir, "events.jsonl"))
	ctx := context.Background()
	for i, course := range []string{"go", "java", "go"} {
		report := feedback.Report{ConversationID: string(rune('a' + i)), CourseID: course, Summary: "texto " + course}
		if err := store.Save(ctx, report); err != nil {
			t.Fatal(err)
		}
	}
	for _, course := range []string{"go", "java"} {
		_ = log.SaveEvent(ctx, feedback.Event{Type: feedback.EventChatOpened, CourseID: course, OccurredAt: time.Unix(1, 0)})
	}
	return dir
}

func runExport(t *testing.T, input string, interactive bool, env map[string]string, args ...string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := execute(context.Background(), args, strings.NewReader(input), &out, interactive, func(key string) string { return env[key] })
	return out.String(), err
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func TestWithoutATerminalItNeverAsksAndWritesBothCSVFilesLikeBefore(t *testing.T) {
	dir := seeded(t)
	out, err := runExport(t, "", false, nil, "-data", dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"reports.csv", "events.csv"} {
		if !exists(filepath.Join(dir, "exports", file)) {
			t.Errorf("%s must be written to <data>/exports", file)
		}
	}
	if strings.Contains(out, "Choose") || !strings.Contains(out, "(3 reports)") || !strings.Contains(out, "(2 events)") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestFlagsDecideAndNothingIsAsked(t *testing.T) {
	dir := seeded(t)
	out, err := runExport(t, "", true, nil, "-data", dir, "-to", "csv", "-what", "reports")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Choose") {
		t.Errorf("with both flags there is nothing to ask:\n%s", out)
	}
	if !exists(filepath.Join(dir, "exports", "reports.csv")) || exists(filepath.Join(dir, "exports", "events.csv")) {
		t.Error("only reports.csv was asked for")
	}
}

func TestOnATerminalItAsksWhereAndThenWhat(t *testing.T) {
	dir := seeded(t)
	out, err := runExport(t, "1\n2\n", true, nil, "-data", dir) // 1 = CSV files, 2 = reports only
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Where do you want to export to?", "CSV files", "JSON Lines", "Notion", "What do you want to export?"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output must contain %q:\n%s", want, out)
		}
	}
	if !exists(filepath.Join(dir, "exports", "reports.csv")) || exists(filepath.Join(dir, "exports", "events.csv")) {
		t.Error("the answers (CSV, reports only) were not followed")
	}
}

func TestOnATerminalItOnlyAsksForWhatIsMissing(t *testing.T) {
	dir := seeded(t)
	out, err := runExport(t, "3\n", true, nil, "-data", dir, "-to", "csv") // 3 = events only
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Where do you want") {
		t.Errorf("-to was given: do not ask where:\n%s", out)
	}
	if exists(filepath.Join(dir, "exports", "reports.csv")) || !exists(filepath.Join(dir, "exports", "events.csv")) {
		t.Error("events only was asked for")
	}
}

func TestJSONLCopyIsMadeInASubfolderAndNeverOverAnotherCopy(t *testing.T) {
	dir := seeded(t)
	out := filepath.Join(t.TempDir(), "out")
	text, err := runExport(t, "", false, nil, "-data", dir, "-out", out, "-to", "jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, filepath.Join(out, "jsonl")) {
		t.Errorf("the output must say where the copy is:\n%s", text)
	}
	copied, _ := storage.NewJSONLStore(filepath.Join(out, "jsonl", "reports.jsonl"))
	if reports, _ := copied.List(context.Background(), ""); len(reports) != 3 {
		t.Fatalf("copied %d reports, want 3", len(reports))
	}
	if _, err := runExport(t, "", false, nil, "-data", dir, "-out", out, "-to", "jsonl"); err == nil || !strings.Contains(err.Error(), "already has data") {
		t.Fatalf("a second copy into the same folder must be refused, got %v", err)
	}
}

func TestTheCourseFilterAppliesToEveryDestination(t *testing.T) {
	dir := seeded(t)
	out := filepath.Join(t.TempDir(), "out")
	if _, err := runExport(t, "", false, nil, "-data", dir, "-out", out, "-to", "jsonl", "-course", "go"); err != nil {
		t.Fatal(err)
	}
	copied, _ := storage.NewJSONLStore(filepath.Join(out, "jsonl", "reports.jsonl"))
	if reports, _ := copied.List(context.Background(), ""); len(reports) != 2 {
		t.Fatalf("only the 2 reports of the course go, got %d", len(reports))
	}
}

func TestNotionNeedsItsSettingsAndSaysAllThatAreMissing(t *testing.T) {
	_, err := runExport(t, "", false, nil, "-data", seeded(t), "-to", "notion")
	if err == nil || !strings.Contains(err.Error(), "NOTION_TOKEN") || !strings.Contains(err.Error(), "NOTION_REPORTS_DATABASE_ID") {
		t.Fatalf("want both variables named, got %v", err)
	}
}

func TestEventsCannotGoToNotion(t *testing.T) {
	env := map[string]string{"NOTION_TOKEN": "t", "NOTION_REPORTS_DATABASE_ID": strings.Repeat("a", 32)}
	_, err := runExport(t, "", false, env, "-data", seeded(t), "-to", "notion", "-what", "events")
	if err == nil || !strings.Contains(err.Error(), "Notion") {
		t.Fatalf("events to Notion must be refused with a reason, got %v", err)
	}
}

func TestAnUnknownDestinationOrKindIsRefused(t *testing.T) {
	for _, flags := range [][]string{{"-to", "postgres"}, {"-what", "everything"}} {
		if _, err := runExport(t, "", false, nil, append([]string{"-data", seeded(t)}, flags...)...); err == nil {
			t.Errorf("%v must be refused", flags)
		}
	}
}

func TestNotionReceivesEveryReportAndOnlyReports(t *testing.T) {
	var created atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet:
			properties := map[string]any{"Name": map[string]any{"type": "title"}}
			for name, kind := range notion.Columns() {
				properties[name] = map[string]any{"type": kind}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"properties": properties})
		case strings.HasSuffix(r.URL.Path, "/query"):
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []any{}, "has_more": false})
		case r.URL.Path == "/v1/pages":
			created.Add(1)
			_, _ = w.Write([]byte(`{"object":"page"}`))
		}
	}))
	defer server.Close()
	env := map[string]string{"NOTION_TOKEN": "t", "NOTION_REPORTS_DATABASE_ID": strings.Repeat("a", 32), "NOTION_API_URL": server.URL}

	out, err := runExport(t, "", false, env, "-data", seeded(t), "-to", "notion")
	if err != nil {
		t.Fatal(err)
	}
	if created.Load() != 3 {
		t.Errorf("3 reports must become 3 pages, got %d", created.Load())
	}
	if !strings.Contains(out, "3 reports") || !strings.Contains(out, "events are not sent to Notion") {
		t.Errorf("the output must say what was sent and what was not:\n%s", out)
	}
}

func TestChoosingNotionOnATerminalSkipsTheWhatQuestion(t *testing.T) {
	_, err := runExport(t, "3\n", true, nil, "-data", seeded(t)) // 3 = Notion, but nothing is configured
	if err == nil || !strings.Contains(err.Error(), "NOTION_TOKEN") {
		t.Fatalf("want the missing settings, got %v", err)
	}
}
