// Package export writes stored feedback in formats for spreadsheets and BI tools.
package export

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

var reportColumns = []string{
	"received_at", "conversation_id", "learner_id", "course_id", "moment", "module_id",
	"experience_level", "sentiment", "satisfaction", "summary", "kind", "topic", "text",
	// Added later: kept at the end so existing column positions do not move.
	"course_name", "module_name",
}

// WriteReportsCSV writes one row per feedback item (long format), so topics can be counted
// with a pivot table. A report without items still gets one row with empty item columns.
func WriteReportsCSV(w io.Writer, reports []feedback.Report) error {
	out := csv.NewWriter(w)
	if err := out.Write(reportColumns); err != nil {
		return err
	}
	for _, report := range reports {
		base := []string{
			timestamp(report.ReceivedAt), report.ConversationID, report.LearnerID, report.CourseID,
			string(report.Moment), report.ModuleID, report.ExperienceLevel, report.Sentiment,
			optionalInt(report.Satisfaction), report.Summary,
		}
		items := reportItems(report)
		if len(items) == 0 {
			items = []kindItem{{}}
		}
		for _, item := range items {
			row := append(append([]string{}, base...), item.kind, string(item.Topic), item.Text,
				report.CourseName, report.ModuleName)
			if err := out.Write(safeRow(row)); err != nil {
				return err
			}
		}
	}
	out.Flush()
	return out.Error()
}

type kindItem struct {
	kind string
	feedback.Item
}

func reportItems(report feedback.Report) []kindItem {
	groups := []struct {
		kind  string
		items []feedback.Item
	}{
		{"expectation", report.Expectations},
		{"concern", report.Concerns},
		{"highlight", report.Highlights},
		{"pain_point", report.PainPoints},
		{"suggestion", report.Suggestions},
	}
	var items []kindItem
	for _, group := range groups {
		for _, item := range group.items {
			items = append(items, kindItem{kind: group.kind, Item: item})
		}
	}
	return items
}

// safeRow stops spreadsheets from running cells as formulas: report text comes from students
// and from the model, so it is untrusted (CSV injection).
func safeRow(row []string) []string {
	for i, cell := range row {
		if cell != "" && strings.IndexByte("=+-@\t\r", cell[0]) >= 0 {
			row[i] = "'" + cell
		}
	}
	return row
}

// SafeCells applies the same protection to any CSV a spreadsheet may open, for adapters that keep
// their data in CSV files too.
func SafeCells(row []string) []string { return safeRow(row) }

func timestamp(at time.Time) string {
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

var eventColumns = []string{
	"occurred_at", "type", "course_id", "learner_id", "moment", "module_id", "conversation_id",
}

// WriteEventsCSV writes one row per usage event, ready for a funnel by course and module.
func WriteEventsCSV(w io.Writer, events []feedback.Event) error {
	out := csv.NewWriter(w)
	if err := out.Write(eventColumns); err != nil {
		return err
	}
	for _, event := range events {
		row := []string{
			timestamp(event.OccurredAt), string(event.Type), event.CourseID, event.LearnerID,
			string(event.Moment), event.ModuleID, event.ConversationID,
		}
		if err := out.Write(safeRow(row)); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}
