package feedback

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

// EventType is one step of the usage funnel: from seeing Sirvi to finishing a conversation.
type EventType string

const (
	EventInvitationShown       EventType = "invitation-shown"
	EventInvitationDismissed   EventType = "invitation-dismissed"
	EventChatOpened            EventType = "chat-opened"
	EventConversationStarted   EventType = "conversation-started"
	EventConversationCompleted EventType = "conversation-completed"
)

// clientEventTypes are the events the widget may report. Started and completed are recorded by
// the server from the conversation itself, so the funnel does not depend on the browser.
var clientEventTypes = []EventType{EventInvitationShown, EventInvitationDismissed, EventChatOpened}

var ErrInvalidEvent = errors.New("invalid event")

type Event struct {
	OccurredAt     time.Time `json:"occurredAt"`
	Type           EventType `json:"type"`
	CourseID       string    `json:"courseId"`
	LearnerID      string    `json:"learnerId"`
	Moment         Moment    `json:"moment"`
	ModuleID       string    `json:"moduleId,omitempty"`
	ConversationID string    `json:"conversationId,omitempty"`
}

// EventStore is the port where usage events are kept.
type EventStore interface {
	SaveEvent(ctx context.Context, event Event) error
	ListEvents(ctx context.Context, courseID string) ([]Event, error)
}

// ValidateClient checks an event sent by the widget.
func (e Event) ValidateClient() error {
	switch {
	case !slices.Contains(clientEventTypes, e.Type):
		return invalidEvent("type %q is not accepted from clients", e.Type)
	case !validMoment(e.Moment):
		return invalidEvent("unknown moment %q", e.Moment)
	case !identifierPattern.MatchString(e.CourseID):
		return invalidEvent("courseId must match %s", identifierPattern)
	case e.ModuleID != "" && !identifierPattern.MatchString(e.ModuleID):
		return invalidEvent("moduleId must match %s", identifierPattern)
	case !opaqueIDPattern.MatchString(e.LearnerID):
		return invalidEvent("learnerId must match %s", opaqueIDPattern)
	case e.ConversationID != "" && !opaqueIDPattern.MatchString(e.ConversationID):
		return invalidEvent("conversationId must match %s", opaqueIDPattern)
	}
	return nil
}

func conversationEvent(eventType EventType, ctx Context, at time.Time) Event {
	return Event{
		OccurredAt:     at,
		Type:           eventType,
		CourseID:       ctx.CourseID,
		LearnerID:      ctx.LearnerID,
		Moment:         ctx.Moment,
		ModuleID:       ctx.ModuleID,
		ConversationID: ctx.ConversationID,
	}
}

func invalidEvent(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidEvent, fmt.Sprintf(format, args...))
}
