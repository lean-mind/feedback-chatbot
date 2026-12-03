package seed

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/insights"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage"
)

var now = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func TestGenerateIsDeterministic(t *testing.T) {
	reportsA, eventsA := Generate(now, 1)
	reportsB, eventsB := Generate(now, 1)
	a, _ := json.Marshal([]any{reportsA, eventsA})
	b, _ := json.Marshal([]any{reportsB, eventsB})
	if string(a) != string(b) {
		t.Fatal("the same seed must produce the same data, so a demo can be reproduced")
	}
	reportsC, _ := Generate(now, 2)
	c, _ := json.Marshal(reportsC)
	first, _ := json.Marshal(reportsA)
	if string(c) == string(first) {
		t.Fatal("another seed should produce other data")
	}
}

func TestGeneratedDataIsValid(t *testing.T) {
	reports, events := Generate(now, 1)
	for _, report := range reports {
		if !uuidPattern.MatchString(report.ConversationID) || !uuidPattern.MatchString(report.LearnerID) {
			t.Fatalf("ids must look like the ones the widget sends: %+v", report)
		}
		if report.Satisfaction != nil && (*report.Satisfaction < 1 || *report.Satisfaction > 5) {
			t.Fatalf("satisfaction out of range: %d", *report.Satisfaction)
		}
		if report.ReceivedAt.After(now) || report.ReceivedAt.Before(now.AddDate(0, 0, -31)) {
			t.Fatalf("report outside the last 30 days: %v", report.ReceivedAt)
		}
		for _, items := range [][]feedback.Item{report.PainPoints, report.Highlights, report.Suggestions, report.Concerns, report.Expectations} {
			for _, item := range items {
				if !slices.Contains(feedback.Topics, item.Topic) || item.Text == "" {
					t.Fatalf("invalid item %+v", item)
				}
			}
		}
		if !report.HasContent() {
			t.Fatalf("a stored report always has something to act on: %+v", report)
		}
	}
	for _, event := range events {
		if event.OccurredAt.After(now) {
			t.Fatalf("event in the future: %+v", event)
		}
		if !uuidPattern.MatchString(event.LearnerID) {
			t.Fatalf("learner id: %+v", event)
		}
	}
}

func TestGeneratedDataShowsEveryDashboardCase(t *testing.T) {
	reports, events := Generate(now, 1)
	courses := insights.Compute(reports, events)
	if len(courses) != 3 {
		t.Fatalf("want 3 courses, got %d", len(courses))
	}
	var few, reliable int
	for _, course := range courses {
		if course.FewRatings {
			few++
		} else if course.AverageSatisfaction != nil {
			reliable++
		}
		if len(course.Problems) == 0 || len(course.Strengths) == 0 {
			t.Errorf("%s should have problems and strengths to chart: %+v", course.CourseID, course)
		}
		f := course.Funnel
		if !(f.Learners >= f.ChatsOpened && f.ChatsOpened >= f.ConversationsStarted && f.ConversationsStarted >= f.ConversationsCompleted) {
			t.Errorf("%s funnel must narrow: %+v", course.CourseID, f)
		}
		if f.InvitationsShown == 0 || f.ConversationsCompleted == 0 {
			t.Errorf("%s funnel is empty: %+v", course.CourseID, f)
		}
	}
	if few != 1 || reliable != 2 {
		t.Errorf("want one course with few ratings and two reliable, got %d and %d", few, reliable)
	}
	if modules := slices.MaxFunc(courses, func(a, b insights.Course) int { return len(a.Modules) - len(b.Modules) }).Modules; len(modules) < 2 {
		t.Errorf("at least one course should compare several modules")
	}
}

func TestPopulateWritesWhatTheServerReads(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	summary, err := Populate(context.Background(), dir, now, 1)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Courses != 3 || summary.Reports == 0 || summary.Events == 0 {
		t.Fatalf("summary = %+v", summary)
	}
	store, _ := storage.NewJSONLStore(filepath.Join(dir, "reports.jsonl"))
	log, _ := storage.NewJSONLEventLog(filepath.Join(dir, "events.jsonl"))
	reports, err := store.List(context.Background(), "")
	if err != nil || len(reports) != summary.Reports {
		t.Fatalf("read back %d reports (err %v), want %d", len(reports), err, summary.Reports)
	}
	if events, err := log.ListEvents(context.Background(), ""); err != nil || len(events) != summary.Events {
		t.Fatalf("read back %d events (err %v), want %d", len(events), err, summary.Events)
	}
}

func TestPopulateNeverMixesWithRealData(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "reports.jsonl")
	if err := os.WriteFile(existing, []byte(`{"courseId":"real"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Populate(context.Background(), dir, now, 1)
	if err == nil {
		t.Fatal("sample data must not be appended to a folder that already has data")
	}
	if !strings.Contains(err.Error(), "npm run seed -- -data .data/demo") {
		t.Fatalf("the error must say how to go on, got: %v", err)
	}
	if got, _ := os.ReadFile(existing); string(got) != `{"courseId":"real"}`+"\n" {
		t.Fatalf("existing data was modified: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "events.jsonl")); err == nil {
		t.Fatal("nothing may be written when the folder is refused")
	}
}

func TestPopulateRefreshesUntouchedSampleData(t *testing.T) {
	dir := t.TempDir()
	first, err := Populate(context.Background(), dir, now, 1)
	if err != nil {
		t.Fatal(err)
	}
	if first.Replaced {
		t.Fatal("nothing to replace the first time")
	}
	before, _ := os.ReadFile(filepath.Join(dir, "reports.jsonl"))

	second, err := Populate(context.Background(), dir, now.Add(48*time.Hour), 2)
	if err != nil {
		t.Fatalf("untouched sample data must be refreshed: %v", err)
	}
	if !second.Replaced {
		t.Error("the summary should say the previous sample data was replaced")
	}
	after, _ := os.ReadFile(filepath.Join(dir, "reports.jsonl"))
	if string(before) == string(after) {
		t.Fatal("the data was not replaced")
	}
	store, _ := storage.NewJSONLStore(filepath.Join(dir, "reports.jsonl"))
	if reports, _ := store.List(context.Background(), ""); len(reports) != second.Reports {
		t.Fatalf("the folder must hold only the new data: %d reports, want %d", len(reports), second.Reports)
	}
}

func TestPopulateNeverReplacesSampleDataThatReceivedMore(t *testing.T) {
	for _, file := range []string{"reports.jsonl", "events.jsonl"} {
		dir := t.TempDir()
		if _, err := Populate(context.Background(), dir, now, 1); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, file)
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString(`{"courseId":"real"}` + "\n")
		f.Close()
		before, _ := os.ReadFile(path)

		if _, err := Populate(context.Background(), dir, now, 2); err == nil {
			t.Fatalf("%s got a new line after seeding: it is no longer pure sample data and must be kept", file)
		}
		if after, _ := os.ReadFile(path); string(after) != string(before) {
			t.Fatalf("%s was modified", file)
		}
	}
}

func TestPopulateIgnoresAForgedMarkerOnRealData(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "reports.jsonl"), []byte(`{"courseId":"real"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, markerFile), []byte(`{"reports":5,"events":9}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Populate(context.Background(), dir, now, 1); err == nil {
		t.Fatal("a marker whose counts do not match the files must not allow overwriting")
	}
}
