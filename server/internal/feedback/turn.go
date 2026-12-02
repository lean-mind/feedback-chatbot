package feedback

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// Report is the structured feedback Sirvi extracts once it has learned something actionable.
type Report struct {
	ReceivedAt      time.Time `json:"receivedAt"`
	CourseID        string    `json:"courseId"`
	Moment          Moment    `json:"moment"`
	ModuleID        string    `json:"moduleId,omitempty"`
	Expectations    []string  `json:"expectations"`
	Concerns        []string  `json:"concerns"`
	Highlights      []string  `json:"highlights"`
	PainPoints      []string  `json:"painPoints"`
	Suggestions     []string  `json:"suggestions"`
	ExperienceLevel string    `json:"experienceLevel"`
	Sentiment       string    `json:"sentiment"`
	Satisfaction    *int      `json:"satisfaction"`
	Summary         string    `json:"summary"`
}

// Turn is Sirvi's answer to the latest student message.
type Turn struct {
	Reply                string  `json:"reply"`
	Feedback             *Report `json:"feedback"`
	ConversationComplete bool    `json:"conversationComplete"`
}

var (
	experienceLevels = []string{"beginner", "intermediate", "advanced", "unknown"}
	sentiments       = []string{"positive", "neutral", "negative", "mixed"}
)

// ParseModelTurn reads the JSON the model returns. It tolerates markdown fences and loose
// types, and always binds the report to the request context instead of trusting the model.
func ParseModelTurn(raw string, ctx Context) (Turn, error) {
	var output struct {
		Reply                string         `json:"reply"`
		ConversationComplete bool           `json:"conversationComplete"`
		Feedback             map[string]any `json:"feedback"`
	}
	if err := json.Unmarshal([]byte(stripCodeFence(raw)), &output); err != nil {
		return Turn{}, fmt.Errorf("%w: %v", ErrInvalidModelOutput, err)
	}
	reply := strings.TrimSpace(output.Reply)
	if reply == "" {
		return Turn{}, fmt.Errorf("%w: empty reply", ErrInvalidModelOutput)
	}
	turn := Turn{Reply: reply, ConversationComplete: output.ConversationComplete}
	if output.Feedback != nil {
		turn.Feedback = parseReport(output.Feedback, ctx)
	}
	return turn, nil
}

func parseReport(fields map[string]any, ctx Context) *Report {
	summary, _ := fields["summary"].(string)
	return &Report{
		CourseID:        ctx.CourseID,
		Moment:          ctx.Moment,
		ModuleID:        ctx.ModuleID,
		Expectations:    textList(fields["expectations"]),
		Concerns:        textList(fields["concerns"]),
		Highlights:      textList(fields["highlights"]),
		PainPoints:      textList(fields["painPoints"]),
		Suggestions:     textList(fields["suggestions"]),
		ExperienceLevel: oneOf(fields["experienceLevel"], experienceLevels, "unknown"),
		Sentiment:       oneOf(fields["sentiment"], sentiments, "neutral"),
		Satisfaction:    satisfaction(fields["satisfaction"]),
		Summary:         strings.TrimSpace(summary),
	}
}

func stripCodeFence(raw string) string {
	text := strings.TrimSpace(raw)
	if !strings.HasPrefix(text, "```") {
		return text
	}
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimPrefix(text, "json")
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text), "```"))
}

func textList(value any) []string {
	items, _ := value.([]any)
	list := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := item.(string); ok && strings.TrimSpace(text) != "" {
			list = append(list, strings.TrimSpace(text))
		}
	}
	return list
}

func oneOf(value any, allowed []string, fallback string) string {
	if text, ok := value.(string); ok && slices.Contains(allowed, text) {
		return text
	}
	return fallback
}

func satisfaction(value any) *int {
	number, ok := value.(float64)
	if !ok || number != math.Trunc(number) || number < 1 || number > 5 {
		return nil
	}
	score := int(number)
	return &score
}
