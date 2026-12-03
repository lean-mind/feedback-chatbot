// Package storagetest is the contract every storage adapter must satisfy. An adapter's own test
// calls RunReportStore or RunEventStore with a constructor of a fresh, empty store; the rules
// below are the ones the domain relies on, so an adapter that passes can be swapped for another.
package storagetest

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

var ctx = context.Background()

func rating(n int) *int { return &n }

func report(conversation, course string, satisfaction *int) feedback.Report {
	return feedback.Report{
		ReceivedAt:      time.Date(2026, 12, 3, 10, 30, 15, 123456789, time.UTC),
		ConversationID:  conversation,
		LearnerID:       "11111111-1111-4111-8111-111111111111",
		CourseID:        course,
		CourseName:      "Curso de «ejemplo», con comas y \"comillas\"",
		Moment:          feedback.ModuleCompleted,
		ModuleID:        "intro",
		ModuleName:      "Introducción",
		Expectations:    []feedback.Item{{Text: "Aprender a evaluar agentes", Topic: feedback.TopicContent}},
		Concerns:        []feedback.Item{},
		Highlights:      []feedback.Item{{Text: "Labs muy prácticos\ncon salto de línea", Topic: feedback.TopicExercises}},
		PainPoints:      []feedback.Item{{Text: "=SUM(A1) el ritmo es rápido", Topic: feedback.TopicPacing}},
		Suggestions:     []feedback.Item{},
		ExperienceLevel: "intermediate",
		Sentiment:       "mixed",
		Satisfaction:    satisfaction,
		Summary:         "Resumen de prueba.",
	}
}

func same(t *testing.T, got, want any) {
	t.Helper()
	a, _ := json.Marshal(got)
	b, _ := json.Marshal(want)
	if string(a) != string(b) {
		t.Fatalf("got  %s\nwant %s", a, b)
	}
}

// RunReportStore checks a feedback.ReportStore. newStore returns a fresh empty store each time.
func RunReportStore(t *testing.T, newStore func(t *testing.T) feedback.ReportStore) {
	t.Run("an empty store lists an empty slice, not nil", func(t *testing.T) {
		got, err := newStore(t).List(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		if got == nil || len(got) != 0 {
			t.Fatalf("got %#v, want an empty non-nil slice", got)
		}
	})

	t.Run("every field survives a save and a list", func(t *testing.T) {
		store := newStore(t)
		full, unrated := report("c-1", "go", rating(4)), report("c-2", "go", nil)
		for _, r := range []feedback.Report{full, unrated} {
			if err := store.Save(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
		got, err := store.List(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		same(t, got, []feedback.Report{full, unrated})
		if got[1].Satisfaction != nil {
			t.Fatal("a report without a rating must stay without one")
		}
	})

	t.Run("listing by course keeps only that course, in order", func(t *testing.T) {
		store := newStore(t)
		a, b, c := report("c-1", "go", nil), report("c-2", "java", nil), report("c-3", "go", nil)
		for _, r := range []feedback.Report{a, b, c} {
			if err := store.Save(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
		got, err := store.List(ctx, "go")
		if err != nil {
			t.Fatal(err)
		}
		same(t, got, []feedback.Report{a, c})
		if none, _ := store.List(ctx, "python"); len(none) != 0 {
			t.Fatalf("unknown course must list nothing, got %d", len(none))
		}
	})

	t.Run("saving a conversation again replaces it and keeps its first position", func(t *testing.T) {
		store := newStore(t)
		first, other := report("c-1", "go", nil), report("c-2", "go", rating(2))
		updated := report("c-1", "go", rating(5))
		updated.Summary = "Segunda versión."
		for _, r := range []feedback.Report{first, other, updated} {
			if err := store.Save(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
		got, err := store.List(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		same(t, got, []feedback.Report{updated, other})
	})

	t.Run("reports without a conversation id are all kept", func(t *testing.T) {
		store := newStore(t)
		a, b := report("", "go", nil), report("", "go", rating(3))
		for _, r := range []feedback.Report{a, b} {
			if err := store.Save(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
		got, _ := store.List(ctx, "")
		same(t, got, []feedback.Report{a, b})
	})

	t.Run("concurrent saves are all stored", func(t *testing.T) {
		store := newStore(t)
		const total = 20
		var wg sync.WaitGroup
		for i := range total {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := store.Save(ctx, report(fmt.Sprintf("c-%02d", i), "go", nil)); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		if got, _ := store.List(ctx, ""); len(got) != total {
			t.Fatalf("got %d reports, want %d", len(got), total)
		}
	})
}

func event(kind feedback.EventType, course, learner string, minute int) feedback.Event {
	return feedback.Event{
		OccurredAt:     time.Date(2026, 12, 3, 9, minute, 0, 500, time.UTC),
		Type:           kind,
		CourseID:       course,
		LearnerID:      learner,
		Moment:         feedback.CourseStart,
		ModuleID:       "intro",
		ConversationID: "22222222-2222-4222-8222-222222222222",
	}
}

// RunEventStore checks a feedback.EventStore. newStore returns a fresh empty store each time.
func RunEventStore(t *testing.T, newStore func(t *testing.T) feedback.EventStore) {
	t.Run("an empty store lists an empty slice, not nil", func(t *testing.T) {
		got, err := newStore(t).ListEvents(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		if got == nil || len(got) != 0 {
			t.Fatalf("got %#v, want an empty non-nil slice", got)
		}
	})

	t.Run("events keep every field and the order they happened in", func(t *testing.T) {
		store := newStore(t)
		want := []feedback.Event{
			event(feedback.EventInvitationShown, "go", "l-1", 1),
			event(feedback.EventChatOpened, "go", "l-1", 2),
			event(feedback.EventInvitationShown, "go", "l-1", 3), // the same event twice is two events
		}
		for _, e := range want {
			if err := store.SaveEvent(ctx, e); err != nil {
				t.Fatal(err)
			}
		}
		got, err := store.ListEvents(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		same(t, got, want)
	})

	t.Run("listing by course keeps only that course", func(t *testing.T) {
		store := newStore(t)
		a, b := event(feedback.EventChatOpened, "go", "l-1", 1), event(feedback.EventChatOpened, "java", "l-2", 2)
		for _, e := range []feedback.Event{a, b} {
			if err := store.SaveEvent(ctx, e); err != nil {
				t.Fatal(err)
			}
		}
		got, _ := store.ListEvents(ctx, "java")
		same(t, got, []feedback.Event{b})
	})

	t.Run("concurrent events are all stored", func(t *testing.T) {
		store := newStore(t)
		const total = 20
		var wg sync.WaitGroup
		for i := range total {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := store.SaveEvent(ctx, event(feedback.EventChatOpened, "go", fmt.Sprintf("l-%02d", i), i)); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		if got, _ := store.ListEvents(ctx, ""); len(got) != total {
			t.Fatalf("got %d events, want %d", len(got), total)
		}
	})
}
