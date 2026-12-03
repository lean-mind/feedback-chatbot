package csvfile

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/export"
	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

var reportColumns = []string{
	"received_at", "conversation_id", "learner_id", "course_id", "course_name", "moment",
	"module_id", "module_name", "experience_level", "sentiment", "satisfaction", "summary",
	"expectations", "concerns", "highlights", "pain_points", "suggestions", "data",
}

// ReportStore implements feedback.ReportStore on a CSV file.
type ReportStore struct{ table *table }

func NewReportStore(path string) (*ReportStore, error) {
	table, err := newTable(path, reportColumns)
	if err != nil {
		return nil, err
	}
	return &ReportStore{table: table}, nil
}

func (s *ReportStore) Save(_ context.Context, report feedback.Report) error {
	data, err := json.Marshal(report)
	if err != nil {
		return err
	}
	cells := map[string]string{
		"received_at": rfc3339(report.ReceivedAt), "conversation_id": report.ConversationID,
		"learner_id": report.LearnerID, "course_id": report.CourseID, "course_name": report.CourseName,
		"moment": string(report.Moment), "module_id": report.ModuleID, "module_name": report.ModuleName,
		"experience_level": report.ExperienceLevel, "sentiment": report.Sentiment,
		"satisfaction": optionalInt(report.Satisfaction), "summary": report.Summary,
		"expectations": itemsText(report.Expectations), "concerns": itemsText(report.Concerns),
		"highlights": itemsText(report.Highlights), "pain_points": itemsText(report.PainPoints),
		"suggestions": itemsText(report.Suggestions), "data": string(data),
	}

	s.table.mu.Lock()
	defer s.table.mu.Unlock()
	current, err := s.table.read()
	if err != nil {
		return err
	}
	if current.damaged {
		if err := s.table.quarantine(current); err != nil {
			return err
		}
	}
	header := current.header
	if header == nil {
		header = reportColumns
	}
	row := make([]string, len(header))
	for i, name := range header {
		row[i] = cells[name]
	}
	row = export.SafeCells(row)
	// The same conversation saved again replaces its row, so the file stays one row per
	// conversation.
	if idColumn := current.column("conversation_id"); report.ConversationID != "" && idColumn >= 0 {
		for i, record := range current.records {
			if idColumn < len(record) && record[idColumn] == report.ConversationID {
				current.records[i] = row
				return s.table.rewrite(header, current.records)
			}
		}
	}
	return s.table.append(header, row)
}

func (s *ReportStore) List(_ context.Context, courseID string) ([]feedback.Report, error) {
	s.table.mu.Lock()
	defer s.table.mu.Unlock()
	current, err := s.table.read()
	if err != nil {
		return nil, err
	}
	reports := []feedback.Report{}
	if current.header == nil {
		return reports, nil
	}
	dataColumn := current.column("data")
	if dataColumn < 0 {
		return nil, fmt.Errorf("%s has no data column: it was not written by this adapter", filepath.Base(s.table.path))
	}
	position := map[string]int{}
	for i, record := range current.records {
		var report feedback.Report
		if dataColumn >= len(record) || json.Unmarshal([]byte(record[dataColumn]), &report) != nil {
			slog.Warn("skipping unreadable CSV row", "file", filepath.Base(s.table.path), "line", current.lines[i])
			continue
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
	return reports, nil
}

var eventColumns = []string{"occurred_at", "type", "course_id", "learner_id", "moment", "module_id", "conversation_id"}

// EventLog implements feedback.EventStore on a CSV file, one row per event.
type EventLog struct{ table *table }

func NewEventLog(path string) (*EventLog, error) {
	table, err := newTable(path, eventColumns)
	if err != nil {
		return nil, err
	}
	return &EventLog{table: table}, nil
}

func (l *EventLog) SaveEvent(_ context.Context, event feedback.Event) error {
	l.table.mu.Lock()
	defer l.table.mu.Unlock()
	current, err := l.table.read()
	if err != nil {
		return err
	}
	if current.damaged {
		if err := l.table.quarantine(current); err != nil {
			return err
		}
	}
	header := current.header
	if header == nil {
		header = eventColumns
	}
	cells := map[string]string{
		"occurred_at": event.OccurredAt.UTC().Format(time.RFC3339Nano), "type": string(event.Type),
		"course_id": event.CourseID, "learner_id": event.LearnerID, "moment": string(event.Moment),
		"module_id": event.ModuleID, "conversation_id": event.ConversationID,
	}
	row := make([]string, len(header))
	for i, name := range header {
		row[i] = cells[name]
	}
	return l.table.append(header, export.SafeCells(row))
}

func (l *EventLog) ListEvents(_ context.Context, courseID string) ([]feedback.Event, error) {
	l.table.mu.Lock()
	defer l.table.mu.Unlock()
	current, err := l.table.read()
	if err != nil {
		return nil, err
	}
	events := []feedback.Event{}
	for i, record := range current.records {
		get := func(name string) string {
			if column := current.column(name); column >= 0 && column < len(record) {
				return record[column]
			}
			return ""
		}
		at, err := time.Parse(time.RFC3339Nano, get("occurred_at"))
		if err != nil {
			slog.Warn("skipping unreadable CSV row", "file", filepath.Base(l.table.path), "line", current.lines[i])
			continue
		}
		if courseID != "" && get("course_id") != courseID {
			continue
		}
		events = append(events, feedback.Event{
			OccurredAt: at, Type: feedback.EventType(get("type")), CourseID: get("course_id"),
			LearnerID: get("learner_id"), Moment: feedback.Moment(get("moment")),
			ModuleID: get("module_id"), ConversationID: get("conversation_id"),
		})
	}
	return events, nil
}

func rfc3339(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.UTC().Format(time.RFC3339)
}

func optionalInt(value *int) string {
	if value == nil {
		return ""
	}
	return strconv.Itoa(*value)
}

func itemsText(items []feedback.Item) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = string(item.Topic) + ": " + item.Text
	}
	return strings.Join(parts, " | ")
}
