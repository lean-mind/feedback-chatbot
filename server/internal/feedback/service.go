package feedback

import (
	"context"
	"fmt"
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
	model LanguageModel
	store ReportStore
	now   func() time.Time
}

func NewService(model LanguageModel, store ReportStore, now func() time.Time) *Service {
	return &Service{model: model, store: store, now: now}
}

// Reply asks the model for Sirvi's next turn and stores the feedback when it carries some.
func (s *Service) Reply(ctx context.Context, conversation Conversation) (Turn, error) {
	if err := conversation.Validate(); err != nil {
		return Turn{}, err
	}
	raw, err := s.model.Complete(ctx, SystemPrompt(conversation.Context), conversation.Messages)
	if err != nil {
		return Turn{}, fmt.Errorf("%w: %v", ErrModelUnavailable, err)
	}
	turn, err := ParseModelTurn(raw, conversation.Context)
	if err != nil {
		return Turn{}, err
	}
	if turn.Feedback != nil {
		turn.Feedback.ReceivedAt = s.now().UTC()
		if err := s.store.Save(ctx, *turn.Feedback); err != nil {
			return Turn{}, fmt.Errorf("save feedback report: %w", err)
		}
	}
	return turn, nil
}

// Reports lists the stored feedback, optionally filtered by course.
func (s *Service) Reports(ctx context.Context, courseID string) ([]Report, error) {
	return s.store.List(ctx, courseID)
}
