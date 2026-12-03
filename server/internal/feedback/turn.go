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
	ConversationID  string    `json:"conversationId"`
	LearnerID       string    `json:"learnerId"`
	CourseID        string    `json:"courseId"`
	CourseName      string    `json:"courseName,omitempty"`
	Moment          Moment    `json:"moment"`
	ModuleID        string    `json:"moduleId,omitempty"`
	ModuleName      string    `json:"moduleName,omitempty"`
	Expectations    []Item    `json:"expectations"`
	Concerns        []Item    `json:"concerns"`
	Highlights      []Item    `json:"highlights"`
	PainPoints      []Item    `json:"painPoints"`
	Suggestions     []Item    `json:"suggestions"`
	ExperienceLevel string    `json:"experienceLevel"`
	Sentiment       string    `json:"sentiment"`
	Satisfaction    *int      `json:"satisfaction"`
	Summary         string    `json:"summary"`
}

// HasContent says whether the report holds anything to act on: at least one idea or a rating.
// Sentiment, experience level and summary alone are not feedback.
func (r Report) HasContent() bool {
	return r.Satisfaction != nil || len(r.Expectations)+len(r.Concerns)+len(r.Highlights)+
		len(r.PainPoints)+len(r.Suggestions) > 0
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
		ConversationID:  ctx.ConversationID,
		LearnerID:       ctx.LearnerID,
		CourseID:        ctx.CourseID,
		CourseName:      ctx.CourseName,
		Moment:          ctx.Moment,
		ModuleID:        ctx.ModuleID,
		ModuleName:      ctx.ModuleName,
		Expectations:    itemList(fields["expectations"]),
		Concerns:        itemList(fields["concerns"]),
		Highlights:      itemList(fields["highlights"]),
		PainPoints:      itemList(fields["painPoints"]),
		Suggestions:     itemList(fields["suggestions"]),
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

// itemList accepts {"text","topic"} objects and, from looser models, plain strings. Unknown or
// missing topics become "other" so the taxonomy stays closed.
func itemList(value any) []Item {
	entries, _ := value.([]any)
	list := make([]Item, 0, len(entries))
	for _, entry := range entries {
		var text, topic string
		switch typed := entry.(type) {
		case string:
			text = typed
		case map[string]any:
			text, _ = typed["text"].(string)
			topic, _ = typed["topic"].(string)
		}
		if text = strings.TrimSpace(text); text == "" {
			continue
		}
		list = append(list, Item{Text: text, Topic: knownTopic(topic)})
	}
	return list
}

func knownTopic(value string) Topic {
	if slices.Contains(Topics, Topic(value)) {
		return Topic(value)
	}
	return TopicOther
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
