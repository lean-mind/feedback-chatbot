package feedback

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"time"
)

// LanguageModel is the port to the LLM provider.
type LanguageModel interface {
	Complete(ctx context.Context, systemPrompt string, messages []Message) (string, error)
}

// ReportStore is the port where structured feedback is kept.
type ReportStore interface {
	Save(ctx context.Context, report Report) error
	List(ctx context.Context, courseID string) ([]Report, error)
}

type Service struct {
	model  LanguageModel
	store  ReportStore
	events EventStore
	now    func() time.Time
}

func NewService(model LanguageModel, store ReportStore, events EventStore, now func() time.Time) *Service {
	return &Service{model: model, store: store, events: events, now: now}
}

// Reply asks the model for Sirvi's next turn and stores the feedback when it carries some.
func (s *Service) Reply(ctx context.Context, conversation Conversation) (Turn, error) {
	if err := conversation.Validate(); err != nil {
		return Turn{}, err
	}
	turn, err := s.askModel(ctx, conversation)
	if errors.Is(err, ErrInvalidModelOutput) {
		// JSON modes can return blank or broken output now and then (DeepSeek documents it);
		// one retry is usually enough.
		turn, err = s.askModel(ctx, conversation)
	}
	if err != nil {
		return Turn{}, err
	}
	// A report with no ideas and no rating (a chat of emojis, a bare goodbye) says nothing: it is
	// not stored and the student is not told it was.
	if turn.Feedback != nil && !turn.Feedback.HasContent() {
		turn.Feedback = nil
	}
	if turn.Feedback != nil {
		turn.Feedback.ReceivedAt = s.now().UTC()
		if err := s.store.Save(ctx, *turn.Feedback); err != nil {
			return Turn{}, fmt.Errorf("save feedback report: %w", err)
		}
	}
	s.recordConversationEvents(ctx, conversation, turn)
	return turn, nil
}

// ratingScale matches how Sirvi words the question ("del 1 al 5", "de 1 a 5", "1-5").
var ratingScale = regexp.MustCompile(`\b1\s*(?:al?|[-–—])\s*5\b`)

// ratingAlreadyAsked says whether one of Sirvi's own messages already asked for the rating.
// The student's messages do not count: they may mention the scale when answering.
func ratingAlreadyAsked(messages []Message) bool {
	for _, message := range messages {
		if message.Role == "assistant" && ratingScale.MatchString(message.Content) {
			return true
		}
	}
	return false
}

// recordConversationEvents keeps the funnel without trusting the browser. A failure here never
// fails the student's turn: it is only logged.
func (s *Service) recordConversationEvents(ctx context.Context, conversation Conversation, turn Turn) {
	var types []EventType
	if studentMessages(conversation.Messages) == 1 {
		types = append(types, EventConversationStarted)
	}
	if turn.ConversationComplete {
		types = append(types, EventConversationCompleted)
	}
	for _, eventType := range types {
		event := conversationEvent(eventType, conversation.Context, s.now().UTC())
		if err := s.events.SaveEvent(ctx, event); err != nil {
			slog.Warn("save usage event failed", "type", eventType, "error", err)
		}
	}
}

// RecordEvent stores a usage event reported by the widget.
func (s *Service) RecordEvent(ctx context.Context, event Event) error {
	if err := event.ValidateClient(); err != nil {
		return err
	}
	event.OccurredAt = s.now().UTC()
	return s.events.SaveEvent(ctx, event)
}

// Events lists the usage events, optionally filtered by course.
func (s *Service) Events(ctx context.Context, courseID string) ([]Event, error) {
	return s.events.ListEvents(ctx, courseID)
}

func studentMessages(messages []Message) int {
	count := 0
	for _, message := range messages {
		if message.Role == "user" {
			count++
		}
	}
	return count
}

func (s *Service) askModel(ctx context.Context, conversation Conversation) (Turn, error) {
	system := SystemPrompt(conversation.Context)
	// The model does not reliably remember that it already asked: the history is the source of
	// truth, so a reminder is added every turn once the question is in it.
	if conversation.Context.Moment == ModuleCompleted && ratingAlreadyAsked(conversation.Messages) {
		system += "\n- You have already asked for the rating in this conversation: do not ask again. " +
			"If the student did not give it, thank them and say goodbye."
	}
	raw, err := s.model.Complete(ctx, system, modelMessages(conversation.Messages))
	if errors.Is(err, ErrInvalidModelOutput) {
		return Turn{}, err
	}
	if err != nil {
		return Turn{}, fmt.Errorf("%w: %v", ErrModelUnavailable, err)
	}
	return ParseModelTurn(raw, conversation.Context)
}

// Reports lists the stored feedback, optionally filtered by course.
func (s *Service) Reports(ctx context.Context, courseID string) ([]Report, error) {
	return s.store.List(ctx, courseID)
}

const jsonReminder = "Answer only with the json object described in the instructions " +
	`("reply", "conversationComplete", "feedback"), no text before or after it.`

// modelMessages prepares the history for a JSON-mode model. The widget stores Sirvi's past turns
// as plain text; sent like that, the model sees itself answering in prose, starts copying it
// after a few turns, and JSON mode then blanks the output. Past replies go back as JSON, and a
// final reminder restates the format.
func modelMessages(history []Message) []Message {
	messages := make([]Message, 0, len(history)+1)
	for _, message := range history {
		if message.Role == "assistant" {
			reply, _ := json.Marshal(struct {
				Reply string `json:"reply"`
			}{message.Content})
			message.Content = string(reply)
		}
		messages = append(messages, message)
	}
	return append(messages, Message{Role: "system", Content: jsonReminder})
}
