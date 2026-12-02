package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

func TestJSONLStoreSavesAndListsByCourse(t *testing.T) {
	store, err := NewJSONLStore(filepath.Join(t.TempDir(), "nested", "reports.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	for _, course := range []string{"agentes-java", "otro-curso", "agentes-java"} {
		report := feedback.Report{ReceivedAt: at, CourseID: course, Summary: "ok", PainPoints: []feedback.Item{}}
		if err := store.Save(ctx, report); err != nil {
			t.Fatal(err)
		}
	}

	all, err := store.List(ctx, "")
	if err != nil || len(all) != 3 {
		t.Fatalf("List(all) = %d reports, err %v", len(all), err)
	}
	course, err := store.List(ctx, "agentes-java")
	if err != nil || len(course) != 2 || !course[0].ReceivedAt.Equal(at) {
		t.Fatalf("List(course) = %+v, err %v", course, err)
	}
}

func TestJSONLStoreListsNothingBeforeTheFirstReport(t *testing.T) {
	store, err := NewJSONLStore(filepath.Join(t.TempDir(), "reports.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	reports, err := store.List(context.Background(), "")
	if err != nil || len(reports) != 0 {
		t.Fatalf("List = %v, err %v", reports, err)
	}
}

func TestJSONLStoreKeepsTheLatestReportOfEachConversation(t *testing.T) {
	store, err := NewJSONLStore(filepath.Join(t.TempDir(), "reports.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	saves := []feedback.Report{
		{ConversationID: "conv-aaaa", CourseID: "agentes-java", Summary: "primera versión", ReceivedAt: at},
		{ConversationID: "conv-bbbb", CourseID: "agentes-java", Summary: "otra conversación", ReceivedAt: at},
		{ConversationID: "conv-aaaa", CourseID: "agentes-java", Summary: "versión final", ReceivedAt: at.Add(time.Minute)},
		{CourseID: "agentes-java", Summary: "sin conversación (formato antiguo)", ReceivedAt: at},
	}
	for _, report := range saves {
		if err := store.Save(ctx, report); err != nil {
			t.Fatal(err)
		}
	}

	reports, err := store.List(ctx, "agentes-java")
	if err != nil {
		t.Fatal(err)
	}
	var summaries []string
	for _, report := range reports {
		summaries = append(summaries, report.Summary)
	}
	want := []string{"versión final", "otra conversación", "sin conversación (formato antiguo)"}
	if strings.Join(summaries, "|") != strings.Join(want, "|") {
		t.Fatalf("summaries = %q, want %q", summaries, want)
	}
}

func TestJSONLStoreReadsReportsWrittenBeforeTopics(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reports.jsonl")
	legacy := `{"receivedAt":"2026-12-02T11:47:00Z","courseId":"ai-dev-labs","moment":"course-start",` +
		`"expectations":["Implementar un flujo de SDD en su empresa"],"concerns":[],"highlights":[],` +
		`"painPoints":[],"suggestions":[],"experienceLevel":"advanced","sentiment":"positive",` +
		`"satisfaction":null,"summary":"Quiere aplicar SDD."}` + "\n"
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := NewJSONLStore(path)
	if err != nil {
		t.Fatal(err)
	}

	reports, err := store.List(context.Background(), "")
	if err != nil {
		t.Fatalf("legacy reports must stay readable: %v", err)
	}
	want := feedback.Item{Text: "Implementar un flujo de SDD en su empresa", Topic: feedback.TopicOther}
	if len(reports) != 1 || len(reports[0].Expectations) != 1 || reports[0].Expectations[0] != want {
		t.Fatalf("reports = %+v", reports)
	}
}
