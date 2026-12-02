package storage

import (
	"context"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

// JSONLEventLog keeps every usage event, in the order they happened.
type JSONLEventLog struct {
	file *jsonlFile[feedback.Event]
}

func NewJSONLEventLog(path string) (*JSONLEventLog, error) {
	file, err := newJSONLFile[feedback.Event](path)
	if err != nil {
		return nil, err
	}
	return &JSONLEventLog{file: file}, nil
}

func (l *JSONLEventLog) SaveEvent(_ context.Context, event feedback.Event) error {
	return l.file.append(event)
}

func (l *JSONLEventLog) ListEvents(_ context.Context, courseID string) ([]feedback.Event, error) {
	events := []feedback.Event{}
	err := l.file.readAll(func(event feedback.Event) {
		if courseID == "" || event.CourseID == courseID {
			events = append(events, event)
		}
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}
