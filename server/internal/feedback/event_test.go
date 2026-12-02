package feedback

import (
	"context"
	"errors"
	"testing"
	"time"
)

func validEvent() Event {
	return Event{
		Type:      EventInvitationShown,
		CourseID:  "agentes-java",
		LearnerID: "1ea7e700-aaaa-4bbb-8ccc-dddddddddddd",
		Moment:    ModuleCompleted,
		ModuleID:  "modelos",
	}
}

func TestClientEventValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Event)
		wantErr bool
	}{
		{name: "invitation shown", mutate: func(*Event) {}},
		{name: "chat opened with its conversation", mutate: func(e *Event) {
			e.Type, e.ConversationID = EventChatOpened, "c0ffee00-1111-4222-8333-444455556666"
		}},
		{name: "server-only type", mutate: func(e *Event) { e.Type = EventConversationCompleted }, wantErr: true},
		{name: "unknown type", mutate: func(e *Event) { e.Type = "page-viewed" }, wantErr: true},
		{name: "unknown moment", mutate: func(e *Event) { e.Moment = "later" }, wantErr: true},
		{name: "missing learner", mutate: func(e *Event) { e.LearnerID = "" }, wantErr: true},
		{name: "unsafe course id", mutate: func(e *Event) { e.CourseID = "Curso Java" }, wantErr: true},
		{name: "learner id that is not a UUID", mutate: func(e *Event) { e.LearnerID = "learner-0001" }, wantErr: true},
		{name: "conversation id that is not a UUID", mutate: func(e *Event) { e.ConversationID = "aaaaaaaa" }, wantErr: true},
		{name: "unsafe conversation id", mutate: func(e *Event) { e.ConversationID = "<x>" }, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := validEvent()
			tt.mutate(&event)
			err := event.ValidateClient()
			if tt.wantErr != (err != nil) || (err != nil && !errors.Is(err, ErrInvalidEvent)) {
				t.Fatalf("ValidateClient() = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type fakeEvents struct{ saved []Event }

func (s *fakeEvents) SaveEvent(_ context.Context, event Event) error {
	s.saved = append(s.saved, event)
	return nil
}

func (s *fakeEvents) ListEvents(context.Context, string) ([]Event, error) { return s.saved, nil }

func TestServiceRecordsUsageEvents(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	t.Run("client events are validated and timestamped", func(t *testing.T) {
		events := &fakeEvents{}
		service := NewService(&fakeModel{}, &fakeStore{}, events, clock)

		if err := service.RecordEvent(context.Background(), validEvent()); err != nil {
			t.Fatal(err)
		}
		if len(events.saved) != 1 || !events.saved[0].OccurredAt.Equal(now) {
			t.Fatalf("saved = %+v", events.saved)
		}
		bad := validEvent()
		bad.Type = EventConversationStarted
		if err := service.RecordEvent(context.Background(), bad); !errors.Is(err, ErrInvalidEvent) {
			t.Fatalf("err = %v, want ErrInvalidEvent", err)
		}
	})

	t.Run("the first student message starts the conversation", func(t *testing.T) {
		events := &fakeEvents{}
		service := NewService(&fakeModel{reply: `{"reply":"Cuéntame más"}`}, &fakeStore{}, events, clock)
		conversation := validConversation()

		if _, err := service.Reply(context.Background(), conversation); err != nil {
			t.Fatal(err)
		}
		conversation.Messages = append(conversation.Messages,
			Message{Role: "assistant", Content: "¿Y?"}, Message{Role: "user", Content: "Nada más"})
		if _, err := service.Reply(context.Background(), conversation); err != nil {
			t.Fatal(err)
		}

		if len(events.saved) != 1 || events.saved[0].Type != EventConversationStarted {
			t.Fatalf("events = %+v, want one conversation-started", events.saved)
		}
		started := events.saved[0]
		if started.ConversationID != conversation.Context.ConversationID || started.LearnerID != conversation.Context.LearnerID ||
			started.CourseID != "agentes-java" || started.Moment != ModuleCompleted || started.ModuleID != "modelos" {
			t.Fatalf("event not bound to the conversation: %+v", started)
		}
	})

	t.Run("a closing turn completes the conversation", func(t *testing.T) {
		events := &fakeEvents{}
		model := &fakeModel{reply: `{"reply":"¡Gracias!","conversationComplete":true}`}
		conversation := validConversation()
		conversation.Messages = append(conversation.Messages,
			Message{Role: "assistant", Content: "¿Algo más?"}, Message{Role: "user", Content: "No"})

		if _, err := NewService(model, &fakeStore{}, events, clock).Reply(context.Background(), conversation); err != nil {
			t.Fatal(err)
		}
		if len(events.saved) != 1 || events.saved[0].Type != EventConversationCompleted {
			t.Fatalf("events = %+v, want one conversation-completed", events.saved)
		}
	})
}
