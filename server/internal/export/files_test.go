package export

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lean-mind/chatbot-feedback/server/internal/feedback"
)

type fakeReports struct {
	reports []feedback.Report
	course  string
	err     error
}

func (f *fakeReports) List(_ context.Context, courseID string) ([]feedback.Report, error) {
	f.course = courseID
	return f.reports, f.err
}

type fakeEvents struct {
	events []feedback.Event
	course string
}

func (f *fakeEvents) ListEvents(_ context.Context, courseID string) ([]feedback.Event, error) {
	f.course = courseID
	return f.events, nil
}

func sampleData() (*fakeReports, *fakeEvents) {
	return &fakeReports{reports: []feedback.Report{{
			ConversationID: "conv-1", CourseID: "agentes-java",
			Concerns: []feedback.Item{{Text: "Ritmo", Topic: feedback.TopicPacing}},
		}}},
		&fakeEvents{events: []feedback.Event{
			{Type: feedback.EventInvitationShown, CourseID: "agentes-java"},
			{Type: feedback.EventChatOpened, CourseID: "agentes-java"},
		}}
}

func TestWriteFilesCreatesBothCSVs(t *testing.T) {
	reports, events := sampleData()
	dir := filepath.Join(t.TempDir(), "nested", "exports")

	result, err := WriteFiles(context.Background(), reports, events, dir, "")
	if err != nil {
		t.Fatal(err)
	}

	if result.Reports != 1 || result.Events != 2 {
		t.Fatalf("result = %+v", result)
	}
	if result.ReportsPath != filepath.Join(dir, "reports.csv") || result.EventsPath != filepath.Join(dir, "events.csv") {
		t.Fatalf("paths = %q %q", result.ReportsPath, result.EventsPath)
	}
	reportsCSV, err := os.ReadFile(result.ReportsPath)
	if err != nil || !strings.Contains(string(reportsCSV), "conv-1") || !strings.Contains(string(reportsCSV), "pacing") {
		t.Fatalf("reports.csv = %q, err %v", reportsCSV, err)
	}
	eventsCSV, err := os.ReadFile(result.EventsPath)
	if err != nil || !strings.Contains(string(eventsCSV), "chat-opened") {
		t.Fatalf("events.csv = %q, err %v", eventsCSV, err)
	}
	info, err := os.Stat(result.ReportsPath)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("students' opinions must not be world-readable: mode %v, err %v", info.Mode().Perm(), err)
	}
}

func TestWriteFilesFiltersAndNamesByCourse(t *testing.T) {
	reports, events := sampleData()
	dir := t.TempDir()

	result, err := WriteFiles(context.Background(), reports, events, dir, "agentes-java")
	if err != nil {
		t.Fatal(err)
	}

	if reports.course != "agentes-java" || events.course != "agentes-java" {
		t.Fatalf("filter not applied: %q %q", reports.course, events.course)
	}
	if filepath.Base(result.ReportsPath) != "reports-agentes-java.csv" || filepath.Base(result.EventsPath) != "events-agentes-java.csv" {
		t.Fatalf("paths = %q %q", result.ReportsPath, result.EventsPath)
	}
}

func TestWriteFilesOverwritesPreviousExports(t *testing.T) {
	dir := t.TempDir()
	reports, events := sampleData()
	if _, err := WriteFiles(context.Background(), reports, events, dir, ""); err != nil {
		t.Fatal(err)
	}
	reports.reports = nil
	events.events = nil

	result, err := WriteFiles(context.Background(), reports, events, dir, "")
	if err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(result.ReportsPath)
	if strings.Contains(string(data), "conv-1") || result.Reports != 0 {
		t.Fatalf("stale rows kept: %q", data)
	}
}

func TestWriteFilesRejectsUnsafeCourseAndStoreErrors(t *testing.T) {
	reports, events := sampleData()
	if _, err := WriteFiles(context.Background(), reports, events, t.TempDir(), "../etc/passwd"); err == nil {
		t.Fatal("a course id with path characters must be rejected")
	}

	reports.err = errors.New("corrupt line")
	dir := t.TempDir()
	if _, err := WriteFiles(context.Background(), reports, events, dir, ""); err == nil {
		t.Fatal("store errors must be returned")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("nothing should be written when reading fails: %v", entries)
	}
}
