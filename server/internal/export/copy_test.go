package export

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

type memory struct {
	reports []feedback.Report
	events  []feedback.Event
	failAt  int // fail the Nth save of reports (1-based), 0 = never
	saves   int
}

func (m *memory) Save(_ context.Context, r feedback.Report) error {
	m.saves++
	if m.failAt != 0 && m.saves == m.failAt {
		return errors.New("notion answered 500 (internal_server_error): boom")
	}
	m.reports = append(m.reports, r)
	return nil
}
func (m *memory) List(_ context.Context, course string) ([]feedback.Report, error) {
	var out []feedback.Report
	for _, r := range m.reports {
		if course == "" || r.CourseID == course {
			out = append(out, r)
		}
	}
	return out, nil
}
func (m *memory) SaveEvent(_ context.Context, e feedback.Event) error {
	m.events = append(m.events, e)
	return nil
}
func (m *memory) ListEvents(_ context.Context, course string) ([]feedback.Event, error) {
	var out []feedback.Event
	for _, e := range m.events {
		if course == "" || e.CourseID == course {
			out = append(out, e)
		}
	}
	return out, nil
}

func source() *memory {
	return &memory{
		reports: []feedback.Report{
			{ConversationID: "c-1", CourseID: "go", Summary: "uno"},
			{ConversationID: "c-2", CourseID: "java", Summary: "dos"},
			{ConversationID: "c-3", CourseID: "go", Summary: "tres"},
		},
		events: []feedback.Event{
			{Type: feedback.EventChatOpened, CourseID: "go", OccurredAt: time.Unix(1, 0)},
			{Type: feedback.EventChatOpened, CourseID: "java", OccurredAt: time.Unix(2, 0)},
		},
	}
}

func TestCopyMovesReportsAndEventsInOrder(t *testing.T) {
	from, to := source(), &memory{}
	counts, err := Copy(context.Background(), Source{Reports: from, Events: from}, Destination{Reports: to, Events: to}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if counts.Reports != 3 || counts.Events != 2 || len(to.reports) != 3 || len(to.events) != 2 || to.reports[2].ConversationID != "c-3" {
		t.Fatalf("counts = %+v, copied %d reports and %d events", counts, len(to.reports), len(to.events))
	}
}

func TestCopyKeepsOnlyTheCourseAsked(t *testing.T) {
	from, to := source(), &memory{}
	counts, err := Copy(context.Background(), Source{Reports: from, Events: from}, Destination{Reports: to, Events: to}, "go", nil)
	if err != nil || counts.Reports != 2 || counts.Events != 1 {
		t.Fatalf("counts = %+v, err = %v", counts, err)
	}
	if _, err := Copy(context.Background(), Source{Reports: from, Events: from}, Destination{Reports: to, Events: to}, "Bad Course!", nil); err == nil {
		t.Fatal("a course that is not a valid id must be refused")
	}
}

func TestCopySkipsWhatHasNoDestination(t *testing.T) {
	from, to := source(), &memory{}
	counts, err := Copy(context.Background(), Source{Reports: from, Events: from}, Destination{Reports: to}, "", nil)
	if err != nil || counts.Events != 0 || len(to.events) != 0 || counts.Reports != 3 {
		t.Fatalf("a destination without an events store must not receive events: %+v %v", counts, err)
	}
}

func TestCopyReportsProgressAndStopsAtTheFirstFailureNamingIt(t *testing.T) {
	from, to := source(), &memory{failAt: 2}
	var seen []string
	counts, err := Copy(context.Background(), Source{Reports: from, Events: from}, Destination{Reports: to, Events: to}, "",
		func(kind string, done, total int) { seen = append(seen, fmt.Sprintf("%s %d/%d", kind, done, total)) })
	if err == nil {
		t.Fatal("a failing destination must stop the copy")
	}
	if !strings.Contains(err.Error(), "report 2 of 3") || !strings.Contains(err.Error(), "500") {
		t.Errorf("the error must say which one failed and why: %v", err)
	}
	if strings.Contains(err.Error(), "dos") {
		t.Errorf("the error must not carry the text of the report: %v", err)
	}
	if counts.Reports != 1 || len(seen) == 0 || seen[0] != "reports 1/3" {
		t.Errorf("counts = %+v, progress = %v", counts, seen)
	}
}

func TestCopyStopsWhenTheContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	from, to := source(), &memory{}
	if _, err := Copy(ctx, Source{Reports: from, Events: from}, Destination{Reports: to, Events: to}, "", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
}

func TestWriteSelectedWritesOnlyTheFilesAsked(t *testing.T) {
	from, dir := source(), t.TempDir()
	result, err := WriteSelected(context.Background(), from, from, dir, "", true, false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Reports != 3 || result.ReportsPath == "" || result.EventsPath != "" {
		t.Fatalf("result = %+v", result)
	}
	if _, err := os.Stat(filepath.Join(dir, "events.csv")); err == nil {
		t.Error("events.csv must not be written when events were not asked for")
	}
	if _, err := os.Stat(filepath.Join(dir, "reports.csv")); err != nil {
		t.Error("reports.csv must be written")
	}
}
