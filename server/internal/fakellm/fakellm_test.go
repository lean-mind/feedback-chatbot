package fakellm

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

func ask(t *testing.T, system string, userTurns ...string) string {
	t.Helper()
	messages := []map[string]string{{"role": "system", "content": system}}
	for i, turn := range userTurns {
		messages = append(messages, map[string]string{"role": "user", "content": turn})
		if i < len(userTurns)-1 {
			messages = append(messages, map[string]string{"role": "assistant", "content": "ok"})
		}
	}
	body, _ := json.Marshal(map[string]any{"model": "x", "messages": messages})
	request := httptest.NewRequest(http.MethodPost, "/chat/completions", bytes.NewReader(body))
	recorder := httptest.NewRecorder()
	Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	var completion struct {
		Choices []struct {
			FinishReason string                   `json:"finish_reason"`
			Message      struct{ Content string } `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &completion); err != nil || len(completion.Choices) != 1 {
		t.Fatalf("bad completion: %v %s", err, recorder.Body.String())
	}
	return completion.Choices[0].Message.Content
}

func TestChatTurnIsReadableByTheServer(t *testing.T) {
	raw := ask(t, "You are Sirvi", "Hola, el curso va muy rápido")
	turn, err := feedback.ParseModelTurn(raw, feedback.Context{CourseID: "c"})
	if err != nil {
		t.Fatalf("not a valid turn: %v\n%s", err, raw)
	}
	if turn.ConversationComplete || turn.Reply == "" {
		t.Fatalf("first turn should be an open reply, got %+v", turn)
	}
}

func TestChatClosesAfterThreeUserTurnsWithReport(t *testing.T) {
	raw := ask(t, "You are Sirvi", "El ritmo es muy rápido", "Los ejercicios son buenos", "Un 4")
	turn, err := feedback.ParseModelTurn(raw, feedback.Context{CourseID: "c"})
	if err != nil {
		t.Fatal(err)
	}
	if !turn.ConversationComplete || turn.Feedback == nil {
		t.Fatalf("should close with a report, got %+v", turn)
	}
	if turn.Feedback.Satisfaction == nil || *turn.Feedback.Satisfaction != 4 {
		t.Fatalf("satisfaction = %v, want 4", turn.Feedback.Satisfaction)
	}
	if !turn.Feedback.HasContent() || len(turn.Feedback.PainPoints)+len(turn.Feedback.Highlights) == 0 {
		t.Fatalf("report has no ideas: %+v", turn.Feedback)
	}
}

func TestSynthesisPromptGetsSynthesisJSON(t *testing.T) {
	raw := ask(t, "You analyse student feedback about one online course for the course team.", "Course: x")
	var synthesis struct {
		Headline string `json:"headline"`
		Improve  []any  `json:"improve"`
		Works    []any  `json:"works"`
	}
	if err := json.Unmarshal([]byte(raw), &synthesis); err != nil || strings.TrimSpace(synthesis.Headline) == "" {
		t.Fatalf("not a synthesis: %v %s", err, raw)
	}
}

func TestOtherPathsAre404(t *testing.T) {
	recorder := httptest.NewRecorder()
	Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
}
