package storage

import (
	"context"

	"github.com/lean-mind/chatbot-feedback/server/internal/feedback"
)

// JSONLStore keeps feedback reports. Each turn of a conversation may append a newer, cumulative
// report; List keeps only the latest per conversation (an append-only upsert, like a Postgres
// ON CONFLICT on conversation_id). Move to a database before running several replicas.
type JSONLStore struct {
	file *jsonlFile[feedback.Report]
}

func NewJSONLStore(path string) (*JSONLStore, error) {
	file, err := newJSONLFile[feedback.Report](path)
	if err != nil {
		return nil, err
	}
	return &JSONLStore{file: file}, nil
}

func (s *JSONLStore) Save(_ context.Context, report feedback.Report) error {
	return s.file.append(report)
}

func (s *JSONLStore) List(_ context.Context, courseID string) ([]feedback.Report, error) {
	reports := []feedback.Report{}
	position := map[string]int{}
	err := s.file.readAll(func(report feedback.Report) {
		if courseID != "" && report.CourseID != courseID {
			return
		}
		if index, seen := position[report.ConversationID]; seen && report.ConversationID != "" {
			reports[index] = report
			return
		}
		position[report.ConversationID] = len(reports)
		reports = append(reports, report)
	})
	if err != nil {
		return nil, err
	}
	return reports, nil
}
