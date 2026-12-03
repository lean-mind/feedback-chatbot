package composition

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/config"
	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/insights"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage/notion"
)

func TestOpenBuildsTheJSONLAdaptersInTheDataFolder(t *testing.T) {
	dir := t.TempDir()
	stores, err := Open(config.Storage{DataDir: dir, Reports: "jsonl", Events: "jsonl"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := stores.Reports.Save(ctx, feedback.Report{ConversationID: "c-1", CourseID: "go"}); err != nil {
		t.Fatal(err)
	}
	if err := stores.Events.SaveEvent(ctx, feedback.Event{Type: feedback.EventChatOpened, CourseID: "go", OccurredAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"reports.jsonl", "events.jsonl"} {
		if matches, _ := filepath.Glob(filepath.Join(dir, file)); len(matches) != 1 {
			t.Errorf("%s must be created in the data folder", file)
		}
	}
}

func TestOpenRefusesAnAdapterItDoesNotKnow(t *testing.T) {
	_, err := Open(config.Storage{DataDir: t.TempDir(), Reports: "postgres", Events: "jsonl"})
	if err == nil || !strings.Contains(err.Error(), "postgres") {
		t.Fatalf("want an error naming the adapter, got %v", err)
	}
	_, err = Open(config.Storage{DataDir: t.TempDir(), Reports: "jsonl", Events: "mongo"})
	if err == nil || !strings.Contains(err.Error(), "mongo") {
		t.Fatalf("want an error naming the adapter, got %v", err)
	}
}

func TestUsesFilesTellsWhenTheDataFolderMustBeWritable(t *testing.T) {
	if !UsesFiles(config.Storage{Reports: "jsonl", Events: "jsonl"}) {
		t.Error("JSON Lines keeps its data in files")
	}
}

func TestOpenBuildsTheCSVAdaptersInTheDataFolder(t *testing.T) {
	dir := t.TempDir()
	stores, err := Open(config.Storage{DataDir: dir, Reports: "csv", Events: "csv"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := stores.Reports.Save(ctx, feedback.Report{ConversationID: "c-1", CourseID: "go"}); err != nil {
		t.Fatal(err)
	}
	if err := stores.Events.SaveEvent(ctx, feedback.Event{Type: feedback.EventChatOpened, CourseID: "go", OccurredAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"reports.csv", "events.csv"} {
		if matches, _ := filepath.Glob(filepath.Join(dir, file)); len(matches) != 1 {
			t.Errorf("%s must be created in the data folder", file)
		}
	}
	if got, _ := stores.Reports.List(ctx, ""); len(got) != 1 {
		t.Errorf("a report saved in CSV must be listed back, got %d", len(got))
	}
}

func TestReportsAndEventsCanUseDifferentAdapters(t *testing.T) {
	dir := t.TempDir()
	stores, err := Open(config.Storage{DataDir: dir, Reports: "csv", Events: "jsonl"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = stores.Reports.Save(ctx, feedback.Report{ConversationID: "c-1", CourseID: "go"})
	_ = stores.Events.SaveEvent(ctx, feedback.Event{Type: feedback.EventChatOpened, CourseID: "go", OccurredAt: time.Now()})
	for _, file := range []string{"reports.csv", "events.jsonl"} {
		if matches, _ := filepath.Glob(filepath.Join(dir, file)); len(matches) != 1 {
			t.Errorf("%s must exist", file)
		}
	}
}

func TestOpenRefusesNotionWithoutSettings(t *testing.T) {
	_, err := Open(config.Storage{DataDir: t.TempDir(), Reports: "notion", Events: "jsonl"})
	if err == nil {
		t.Fatal("Notion without token and database must be refused")
	}
}

func TestUsesFilesIsFalseOnlyWhenNothingIsKeptInTheFolder(t *testing.T) {
	// Events can never go to Notion, so some adapter always writes files: the folder must be writable.
	if !UsesFiles(config.Storage{Reports: "notion", Events: "jsonl"}) {
		t.Error("events in JSON Lines still need the data folder")
	}
}

func TestOpenNotionChecksTheDatabaseWithTheConfiguredTokenAndAddress(t *testing.T) {
	var gotAuth, gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		properties := map[string]any{"Name": map[string]any{"type": "title"}}
		for name, kind := range notion.Columns() {
			properties[name] = map[string]any{"type": kind}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"properties": properties})
	}))
	defer server.Close()

	stores, err := Open(config.Storage{
		DataDir: t.TempDir(), Reports: "notion", Events: "jsonl", NotionToken: "secret_abc",
		NotionReportsDatabase: "0123456789abcdef0123456789abcdef", NotionBaseURL: server.URL,
	})
	if err != nil || stores.Reports == nil {
		t.Fatalf("a database with the expected columns must open: %v", err)
	}
	if gotAuth != "Bearer secret_abc" || gotPath != "/v1/databases/0123456789abcdef0123456789abcdef" {
		t.Errorf("the check must use the configured token and database: %q %q", gotAuth, gotPath)
	}
}

func TestOpenNotionStopsTheStartWhenTheDatabaseLooksWrong(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"properties": map[string]any{"Name": map[string]any{"type": "title"}}})
	}))
	defer server.Close()
	_, err := Open(config.Storage{
		DataDir: t.TempDir(), Reports: "notion", Events: "jsonl", NotionToken: "t",
		NotionReportsDatabase: "0123456789abcdef0123456789abcdef", NotionBaseURL: server.URL,
	})
	if err == nil || !strings.Contains(err.Error(), "expected columns") {
		t.Fatalf("a database without the columns must stop the start, got %v", err)
	}
}

func TestOpenJSONLDestinationWritesIntoAFolderAndNeverIntoOneWithData(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "copy")
	stores, err := OpenDestination("jsonl", dir, config.Notion{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := stores.Reports.Save(ctx, feedback.Report{ConversationID: "c-1", CourseID: "go"}); err != nil {
		t.Fatal(err)
	}
	if err := stores.Events.SaveEvent(ctx, feedback.Event{Type: feedback.EventChatOpened, CourseID: "go", OccurredAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenDestination("jsonl", dir, config.Notion{}); err == nil || !strings.Contains(err.Error(), "already has data") {
		t.Fatalf("copying again into a folder that has data would duplicate events: %v", err)
	}
}

func TestOpenNotionDestinationOnlyTakesReports(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		properties := map[string]any{"Name": map[string]any{"type": "title"}}
		for name, kind := range notion.Columns() {
			properties[name] = map[string]any{"type": kind}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"properties": properties})
	}))
	defer server.Close()
	stores, err := OpenDestination("notion", "", config.Notion{Token: "t", ReportsDatabase: "0123456789abcdef0123456789abcdef", BaseURL: server.URL})
	if err != nil || stores.Reports == nil || stores.Events != nil {
		t.Fatalf("Notion takes reports only: %+v, %v", stores, err)
	}
	if _, err := OpenDestination("postgres", "", config.Notion{}); err == nil {
		t.Fatal("an unknown destination must be refused")
	}
}

func TestOpenDashboardPublisherWritesTheFiles(t *testing.T) {
	dir := t.TempDir()
	publisher, err := OpenPublisher("dashboard", dir, config.Notion{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := publisher.Publish(context.Background(), insights.Insights{GeneratedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if matches, _ := filepath.Glob(filepath.Join(dir, "dashboard.html")); len(matches) != 1 {
		t.Error("dashboard.html must be written in the folder")
	}
}

func TestOpenNotionPublisherChecksTheCoursesDatabase(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewEncoder(w).Encode(map[string]any{"properties": map[string]any{"Course ID": map[string]any{"type": "rich_text"}}})
	}))
	defer server.Close()
	publisher, err := OpenPublisher("notion", "", config.Notion{Token: "t", CoursesDatabase: strings.Repeat("a", 32), BaseURL: server.URL})
	if err != nil || publisher == nil {
		t.Fatalf("a courses database with a Course ID column must open: %v", err)
	}
	if gotPath != "/v1/databases/"+strings.Repeat("a", 32) {
		t.Errorf("the check must read the courses database, read %q", gotPath)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"properties": map[string]any{}})
	}))
	defer bad.Close()
	if _, err := OpenPublisher("notion", "", config.Notion{Token: "t", CoursesDatabase: strings.Repeat("a", 32), BaseURL: bad.URL}); err == nil ||
		!strings.Contains(err.Error(), "Course ID") {
		t.Fatalf("a database without the column must stop the command, got %v", err)
	}
	if _, err := OpenPublisher("slack", "", config.Notion{}); err == nil {
		t.Fatal("an unknown publisher must be refused")
	}
}
