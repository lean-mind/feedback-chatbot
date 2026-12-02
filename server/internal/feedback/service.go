package feedback

import (
	"context"
	"errors"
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
	turn, err := s.askModel(ctx, conversation)
	if errors.Is(err, ErrInvalidModelOutput) {
		// JSON modes can return blank or broken output now and then (DeepSeek documents it);
		// one retry is usually enough.
		turn, err = s.askModel(ctx, conversation)
	}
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

func (s *Service) askModel(ctx context.Context, conversation Conversation) (Turn, error) {
	raw, err := s.model.Complete(ctx, SystemPrompt(conversation.Context), conversation.Messages)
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
