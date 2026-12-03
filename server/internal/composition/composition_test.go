package composition

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/config"
	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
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
