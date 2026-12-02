// Package reports stores feedback reports as JSON Lines on a persistent volume.
package reports

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/leanmind/sirvi-feedback/internal/feedback"
)

// JSONLStore appends one report per line. Each turn of a conversation may append a newer,
// cumulative report; List keeps only the latest per conversation (an append-only upsert, like a
// Postgres ON CONFLICT on conversation_id). It suits a single server instance; move to a database
// before running several replicas.
type JSONLStore struct {
	path string
	mu   sync.Mutex
}

func NewJSONLStore(path string) (*JSONLStore, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create reports directory: %w", err)
	}
	return &JSONLStore{path: path}, nil
}

func (s *JSONLStore) Save(_ context.Context, report feedback.Report) error {
	line, err := json.Marshal(report)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	if _, err := file.Write(append(line, '\n')); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func (s *JSONLStore) List(_ context.Context, courseID string) ([]feedback.Report, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return []feedback.Report{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reports := []feedback.Report{}
	position := map[string]int{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		var report feedback.Report
		if err := json.Unmarshal(scanner.Bytes(), &report); err != nil {
			return nil, fmt.Errorf("read reports: %w", err)
		}
		if courseID != "" && report.CourseID != courseID {
			continue
		}
		if index, seen := position[report.ConversationID]; seen && report.ConversationID != "" {
			reports[index] = report
			continue
		}
		position[report.ConversationID] = len(reports)
		reports = append(reports, report)
	}
	return reports, scanner.Err()
}
