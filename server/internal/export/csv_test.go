package export

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

func readCSV(t *testing.T, data []byte) [][]string {
	t.Helper()
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		t.Fatalf("invalid CSV: %v\n%s", err, data)
	}
	return rows
}

func TestReportsCSVHasOneRowPerItem(t *testing.T) {
	satisfaction := 4
	reports := []feedback.Report{
		{
			ReceivedAt:      time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
			ConversationID:  "conv-1",
			LearnerID:       "learner-1",
			CourseID:        "agentes-java",
			CourseName:      "Agentes en Java",
			Moment:          feedback.ModuleCompleted,
			ModuleName:      "Modelos",
			ModuleID:        "modelos",
			Expectations:    []feedback.Item{{Text: "Aplicarlo en la empresa", Topic: feedback.TopicApplicability}},
			PainPoints:      []feedback.Item{{Text: "El lab 3, va rápido", Topic: feedback.TopicPacing}},
			ExperienceLevel: "intermediate",
			Sentiment:       "mixed",
			Satisfaction:    &satisfaction,
			Summary:         "Le gusta, pero pide más pausa.",
		},
		{ConversationID: "conv-2", CourseID: "agentes-java", Moment: feedback.CourseStart, Sentiment: "neutral"},
	}
	var out bytes.Buffer
	if err := WriteReportsCSV(&out, reports); err != nil {
		t.Fatal(err)
	}
	rows := readCSV(t, out.Bytes())

	wantHeader := []string{"received_at", "conversation_id", "learner_id", "course_id", "moment", "module_id",
		"experience_level", "sentiment", "satisfaction", "summary", "kind", "topic", "text",
		"course_name", "module_name"}
	if len(rows) != 4 || len(rows[0]) != len(wantHeader) {
		t.Fatalf("rows = %q", rows)
	}
	for i, column := range wantHeader {
		if rows[0][i] != column {
			t.Fatalf("header = %q, want %q", rows[0], wantHeader)
		}
	}
	expectation := rows[1]
	if expectation[0] != "2026-12-02T10:00:00Z" || expectation[1] != "conv-1" || expectation[8] != "4" ||
		expectation[10] != "expectation" || expectation[11] != "applicability" || expectation[12] != "Aplicarlo en la empresa" {
		t.Fatalf("expectation row = %q", expectation)
	}
	if expectation[13] != "Agentes en Java" || expectation[14] != "Modelos" {
		t.Fatalf("names at the end of the row = %q", expectation)
	}
	if rows[2][10] != "pain_point" || rows[2][12] != "El lab 3, va rápido" {
		t.Fatalf("pain point row = %q", rows[2])
	}
	if withoutItems := rows[3]; withoutItems[1] != "conv-2" || withoutItems[8] != "" || withoutItems[10] != "" {
		t.Fatalf("report without items must still have one row with empty satisfaction: %q", withoutItems)
	}
}

func TestCSVNeutralisesSpreadsheetFormulas(t *testing.T) {
	reports := []feedback.Report{{
		ConversationID: "conv-1",
		Summary:        "=HYPERLINK(\"https://evil.example\")",
		Concerns:       []feedback.Item{{Text: "+SUM(A1:A9)", Topic: feedback.TopicOther}, {Text: "-1 de nota", Topic: feedback.TopicOther}, {Text: "@cmd", Topic: feedback.TopicOther}},
	}}
	var out bytes.Buffer
	if err := WriteReportsCSV(&out, reports); err != nil {
		t.Fatal(err)
	}
	rows := readCSV(t, out.Bytes())
	for _, row := range rows[1:] {
		for _, cell := range []string{row[9], row[12]} {
			if cell != "" && (cell[0] == '=' || cell[0] == '+' || cell[0] == '-' || cell[0] == '@') {
				t.Fatalf("cell %q can run as a formula", cell)
			}
		}
	}
	if rows[1][12] != "'+SUM(A1:A9)" {
		t.Fatalf("text = %q, want it prefixed with a quote", rows[1][12])
	}
}

func TestEventsCSV(t *testing.T) {
	events := []feedback.Event{{
		OccurredAt:     time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC),
		Type:           feedback.EventChatOpened,
		CourseID:       "agentes-java",
		LearnerID:      "learner-1",
		Moment:         feedback.ModuleCompleted,
		ModuleID:       "modelos",
		ConversationID: "conv-1",
	}}
	var out bytes.Buffer
	if err := WriteEventsCSV(&out, events); err != nil {
		t.Fatal(err)
	}
	rows := readCSV(t, out.Bytes())
	want := [][]string{
		{"occurred_at", "type", "course_id", "learner_id", "moment", "module_id", "conversation_id"},
		{"2026-12-02T12:00:00Z", "chat-opened", "agentes-java", "learner-1", "module-completed", "modelos", "conv-1"},
	}
	if len(rows) != 2 || strings.Join(rows[0], ",") != strings.Join(want[0], ",") || strings.Join(rows[1], ",") != strings.Join(want[1], ",") {
		t.Fatalf("rows = %q, want %q", rows, want)
	}
}
