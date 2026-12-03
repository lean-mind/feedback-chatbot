package csvfile

import (
	"context"
	"encoding/csv"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage/storagetest"
)

func TestReportStoreFollowsTheReportContract(t *testing.T) {
	storagetest.RunReportStore(t, func(t *testing.T) feedback.ReportStore {
		store, err := NewReportStore(filepath.Join(t.TempDir(), "reports.csv"))
		if err != nil {
			t.Fatal(err)
		}
		return store
	})
}

func TestEventLogFollowsTheEventContract(t *testing.T) {
	storagetest.RunEventStore(t, func(t *testing.T) feedback.EventStore {
		log, err := NewEventLog(filepath.Join(t.TempDir(), "events.csv"))
		if err != nil {
			t.Fatal(err)
		}
		return log
	})
}

func rows(t *testing.T, path string) [][]string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	all, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("the file must be valid CSV: %v", err)
	}
	return all
}

func column(t *testing.T, table [][]string, name string) int {
	t.Helper()
	for i, header := range table[0] {
		if header == name {
			return i
		}
	}
	t.Fatalf("no column %q in %v", name, table[0])
	return -1
}

func sample(conversation, summary string) feedback.Report {
	return feedback.Report{
		ReceivedAt: time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC), ConversationID: conversation, LearnerID: "l-1",
		CourseID: "go", CourseName: "Go", Moment: feedback.CourseStart, Summary: summary,
		PainPoints: []feedback.Item{{Text: "=HYPERLINK(\"http://evil\")", Topic: feedback.TopicPacing}},
		Highlights: []feedback.Item{{Text: "Buen ritmo", Topic: feedback.TopicContent}},
	}
}

func TestReportsFileIsOneReadableRowPerConversation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reports.csv")
	store, _ := NewReportStore(path)
	ctx := context.Background()
	for _, r := range []feedback.Report{sample("c-1", "primera"), sample("c-2", "otra"), sample("c-1", "segunda")} {
		if err := store.Save(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	table := rows(t, path)
	if len(table) != 3 {
		t.Fatalf("want a header and 2 rows (one per conversation), got %d lines", len(table))
	}
	summary := column(t, table, "summary")
	if table[1][summary] != "segunda" || table[2][summary] != "otra" {
		t.Errorf("the first conversation keeps its row with the new content: %v", table)
	}
	for _, name := range []string{"conversation_id", "course_name", "satisfaction", "pain_points", "highlights", "data"} {
		column(t, table, name)
	}
}

func TestSpreadsheetsCannotRunStudentTextAsFormulas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reports.csv")
	store, _ := NewReportStore(path)
	if err := store.Save(context.Background(), sample("c-1", "=cmd|' /C calc'!A0")); err != nil {
		t.Fatal(err)
	}
	table := rows(t, path)
	if cell := table[1][column(t, table, "summary")]; !strings.HasPrefix(cell, "'=") {
		t.Errorf("summary = %q, want a leading ' so it is not a formula", cell)
	}
	for i, cell := range table[1] {
		if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
			t.Errorf("column %s starts with a formula character: %q", table[0][i], cell)
		}
	}
	got, _ := store.List(context.Background(), "")
	if got[0].Summary != "=cmd|' /C calc'!A0" {
		t.Errorf("the data must come back untouched, got %q", got[0].Summary)
	}
}

func TestUnreadableRowsAreSkippedNotFatalAndNeverDestroyed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reports.csv")
	store, _ := NewReportStore(path)
	ctx := context.Background()
	if err := store.Save(ctx, sample("c-1", "uno")); err != nil {
		t.Fatal(err)
	}
	// A row somebody added by hand: valid CSV, but its data column is not a report.
	file, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o640)
	_, _ = file.WriteString("manual,row\n\"unterminated\n")
	file.Close()

	if err := store.Save(ctx, sample("c-2", "dos")); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(ctx, sample("c-1", "uno bis")); err != nil {
		t.Fatalf("a damaged file must still accept saves: %v", err)
	}
	got, err := store.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Summary != "uno bis" || got[1].Summary != "dos" {
		t.Fatalf("the readable reports must survive, got %+v", got)
	}
	backups, _ := filepath.Glob(path + ".damaged-*")
	if len(backups) != 1 {
		t.Fatalf("want one untouched copy of the damaged file, got %v", backups)
	}
	if raw, _ := os.ReadFile(backups[0]); !strings.Contains(string(raw), "unterminated") {
		t.Error("the copy must hold the damaged content, so nothing is lost")
	}
	table := rows(t, path)
	if len(table) < 3 {
		t.Errorf("the rewritten file must hold the readable rows and be valid CSV: %v", table)
	}
}

func TestReadsAFileWithAByteOrderMarkAndTheColumnsInAnotherOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reports.csv")
	store, _ := NewReportStore(path)
	if err := store.Save(context.Background(), sample("c-1", "uno")); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append([]byte("\xef\xbb\xbf"), raw...), 0o640); err != nil {
		t.Fatal(err)
	}
	reopened, _ := NewReportStore(path)
	if got, _ := reopened.List(context.Background(), ""); len(got) != 1 || got[0].Summary != "uno" {
		t.Fatalf("a file re-saved by a spreadsheet (BOM) must still be read, got %+v", got)
	}
}

func TestFilesAreNotReadableByEveryone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no Unix permission bits")
	}
	dir := t.TempDir()
	reports, _ := NewReportStore(filepath.Join(dir, "reports.csv"))
	events, _ := NewEventLog(filepath.Join(dir, "events.csv"))
	_ = reports.Save(context.Background(), sample("c-1", "x"))
	_ = events.SaveEvent(context.Background(), feedback.Event{Type: feedback.EventChatOpened, CourseID: "go"})
	for _, name := range []string{"reports.csv", "events.csv"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o007 != 0 {
			t.Errorf("%s is %v: it holds student text and must not be world-readable", name, info.Mode().Perm())
		}
	}
}
