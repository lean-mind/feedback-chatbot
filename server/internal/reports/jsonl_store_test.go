package reports

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/leanmind/sirvi-feedback/internal/feedback"
)

func TestJSONLStoreSavesAndListsByCourse(t *testing.T) {
	store, err := NewJSONLStore(filepath.Join(t.TempDir(), "nested", "reports.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	for _, course := range []string{"agentes-java", "otro-curso", "agentes-java"} {
		report := feedback.Report{ReceivedAt: at, CourseID: course, Summary: "ok", PainPoints: []string{}}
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
