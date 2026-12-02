package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/lean-mind/chatbot-feedback/server/internal/feedback"
)

func TestJSONLEventLogKeepsEveryEventInOrder(t *testing.T) {
	log, err := NewJSONLEventLog(filepath.Join(t.TempDir(), "nested", "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	at := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	for i, eventType := range []feedback.EventType{
		feedback.EventInvitationShown, feedback.EventChatOpened, feedback.EventInvitationShown,
	} {
		course := "agentes-java"
		if i == 1 {
			course = "otro-curso"
		}
		event := feedback.Event{OccurredAt: at.Add(time.Duration(i) * time.Minute), Type: eventType, CourseID: course}
		if err := log.SaveEvent(ctx, event); err != nil {
			t.Fatal(err)
		}
	}

	all, err := log.ListEvents(ctx, "")
	if err != nil || len(all) != 3 || all[1].Type != feedback.EventChatOpened {
		t.Fatalf("ListEvents(all) = %+v, err %v", all, err)
	}
	course, err := log.ListEvents(ctx, "agentes-java")
	if err != nil || len(course) != 2 || !course[1].OccurredAt.Equal(at.Add(2*time.Minute)) {
		t.Fatalf("ListEvents(course) = %+v, err %v", course, err)
	}
	empty, err := NewJSONLEventLog(filepath.Join(t.TempDir(), "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if none, err := empty.ListEvents(ctx, ""); err != nil || len(none) != 0 {
		t.Fatalf("empty log = %v, err %v", none, err)
	}
}
