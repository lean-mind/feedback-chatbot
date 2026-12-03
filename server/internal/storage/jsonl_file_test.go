package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	previous := slog.Default()
	var out bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &out
}

func reportLine(t *testing.T, conversationID string) string {
	t.Helper()
	line, err := json.Marshal(feedback.Report{ConversationID: conversationID, CourseID: "agentes-java", Summary: "ok"})
	if err != nil {
		t.Fatal(err)
	}
	return string(line)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
}

func conversations(reports []feedback.Report) []string {
	ids := []string{}
	for _, r := range reports {
		ids = append(ids, r.ConversationID)
	}
	return ids
}

func TestReadSkipsUnreadableLinesAndKeepsTheRest(t *testing.T) {
	logs := captureLogs(t)
	path := filepath.Join(t.TempDir(), "reports.jsonl")
	secret := "Telefónica Madrid, Marta"
	writeFile(t, path, strings.Join([]string{
		reportLine(t, "c1"),
		`{"conversationId": 5, "summary": "` + secret + `"}`, // wrong type
		"",
		"   ",
		`not json at all ` + secret,
		reportLine(t, "c2"),
	}, "\n")+"\n")
	store, err := NewJSONLStore(path)
	if err != nil {
		t.Fatal(err)
	}

	reports, err := store.List(context.Background(), "")
	if err != nil {
		t.Fatalf("one bad line must not break every read: %v", err)
	}
	if got := conversations(reports); len(got) != 2 || got[0] != "c1" || got[1] != "c2" {
		t.Fatalf("conversations = %v, want c1 and c2", got)
	}
	logged := logs.String()
	for _, want := range []string{"reports.jsonl", "line=2", "line=5"} {
		if !strings.Contains(logged, want) {
			t.Errorf("warning does not name %q:\n%s", want, logged)
		}
	}
	if strings.Contains(logged, "Marta") || strings.Contains(logged, "Telefónica") {
		t.Fatal("student text must never reach the logs")
	}
	if strings.Contains(logged, "line=3") || strings.Contains(logged, "line=4") {
		t.Fatal("blank lines are not corruption and must not warn")
	}
}

func TestReadAcceptsABOMAndVeryLongLines(t *testing.T) {
	logs := captureLogs(t)
	path := filepath.Join(t.TempDir(), "reports.jsonl")
	huge := strings.Repeat("x", 2*1024*1024)
	big, err := json.Marshal(feedback.Report{ConversationID: "big", CourseID: "agentes-java", Summary: huge})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, "\xef\xbb\xbf"+reportLine(t, "c1")+"\n"+strings.Repeat("{", 2*1024*1024)+"\n"+string(big)+"\n"+reportLine(t, "c2")+"\n")
	store, _ := NewJSONLStore(path)

	reports, err := store.List(context.Background(), "")
	if err != nil {
		t.Fatalf("long lines must not abort the read: %v", err)
	}
	if got := conversations(reports); strings.Join(got, ",") != "c1,big,c2" {
		t.Fatalf("conversations = %v, want c1, big, c2 (BOM tolerated, long valid line kept, long garbage skipped)", got)
	}
	if strings.Count(logs.String(), "unreadable line") != 1 {
		t.Fatalf("want exactly one warning:\n%s", logs.String())
	}
}

func TestAppendAfterATruncatedLastLineDoesNotLoseTheNewReport(t *testing.T) {
	logs := captureLogs(t)
	path := filepath.Join(t.TempDir(), "reports.jsonl")
	writeFile(t, path, reportLine(t, "c1")+"\n"+`{"conversationId":"c2","courseId":"agentes-ja`) // cut by a crash, no newline
	store, _ := NewJSONLStore(path)

	if err := store.Save(context.Background(), feedback.Report{ConversationID: "c3", CourseID: "agentes-java"}); err != nil {
		t.Fatal(err)
	}
	reports, err := store.List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if got := conversations(reports); strings.Join(got, ",") != "c1,c3" {
		t.Fatalf("conversations = %v, want c1 and c3: the new report must not be glued to the cut line", got)
	}
	if strings.Count(logs.String(), "unreadable line") != 1 {
		t.Fatalf("want one warning for the cut line:\n%s", logs.String())
	}

	// A healthy file gets no extra blank lines.
	clean := filepath.Join(t.TempDir(), "clean.jsonl")
	cleanStore, _ := NewJSONLStore(clean)
	for _, id := range []string{"a", "b"} {
		if err := cleanStore.Save(context.Background(), feedback.Report{ConversationID: id}); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(clean)
	if strings.Contains(string(data), "\n\n") || strings.Count(string(data), "\n") != 2 {
		t.Fatalf("clean file = %q", data)
	}
}

func TestEventsLogSharesTheSameResilience(t *testing.T) {
	captureLogs(t)
	path := filepath.Join(t.TempDir(), "events.jsonl")
	writeFile(t, path, `{"type":"chat-opened","courseId":"a","learnerId":"l"}`+"\n"+`{"type":`+"\n"+`{"type":"invitation-shown","courseId":"a","learnerId":"l"}`+"\n")
	log, err := NewJSONLEventLog(path)
	if err != nil {
		t.Fatal(err)
	}
	events, err := log.ListEvents(context.Background(), "")
	if err != nil || len(events) != 2 {
		t.Fatalf("events = %d, err = %v; want the 2 readable events", len(events), err)
	}
}

func TestCheckWritableAcceptsAFolderItCanWriteTo(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "data") // missing: it is created, as the stores do
	if err := CheckWritable(dir); err != nil {
		t.Fatalf("a folder that can be created and written must pass: %v", err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("the probe must clean up after itself, found %d entries", len(entries))
	}
}

func TestCheckWritableExplainsAReadOnlyFolder(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if _, err := os.Create(filepath.Join(dir, "probe")); err == nil {
		t.Skip("this user can write to read-only folders (root?), the scenario cannot be reproduced")
	}

	err := CheckWritable(dir)
	if err == nil {
		t.Fatal("a read-only data folder must be reported at startup, not as a 500 for every student")
	}
	for _, want := range []string{dir, "writable", "volume"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}
