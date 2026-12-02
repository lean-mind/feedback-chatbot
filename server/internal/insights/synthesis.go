package insights

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

// Point is one thing to improve, or one that works, written by the model from the comments.
type Point struct {
	Title  string         `json:"title"`
	Detail string         `json:"detail"`
	Topic  feedback.Topic `json:"topic"`
}

type Synthesis struct {
	Headline string  `json:"headline"`
	Improve  []Point `json:"improve"`
	Works    []Point `json:"works"`
}

// Insights is the whole dashboard: every course, best rated first.
type Insights struct {
	GeneratedAt time.Time `json:"generatedAt"`
	Courses     []Course  `json:"courses"`
}

var errInvalidSynthesis = errors.New("invalid synthesis output")

// describe turns a synthesis error into a short cause that is safe to show and to store.
func describe(err error) string {
	if errors.Is(err, errInvalidSynthesis) {
		return "El modelo devolvió una respuesta que no se pudo leer."
	}
	return "El modelo no respondió. Revisa la clave y el saldo."
}

// Outcome says how many courses needed a synthesis (they have comments) and how many failed.
func (i Insights) Outcome() (attempted, failed int) {
	for _, course := range i.Courses {
		if course.Synthesis != nil || course.SynthesisError != "" {
			attempted++
		}
		if course.SynthesisError != "" {
			failed++
		}
	}
	return attempted, failed
}

// Synthesizer asks the language model to summarise the comments of one course.
type Synthesizer struct{ model feedback.LanguageModel }

func NewSynthesizer(model feedback.LanguageModel) *Synthesizer { return &Synthesizer{model: model} }

// Build computes the numbers and adds a synthesis to every course that has comments. A failed
// synthesis is recorded on its course and does not stop the others.
func Build(ctx context.Context, reports []feedback.Report, events []feedback.Event, synth *Synthesizer, now time.Time) Insights {
	courses := Compute(reports, events)
	byCourse := map[string][]feedback.Report{}
	for _, report := range reports {
		byCourse[report.CourseID] = append(byCourse[report.CourseID], report)
	}
	for i := range courses {
		courseReports := byCourse[courses[i].CourseID]
		if !hasComments(courseReports) {
			continue
		}
		synthesis, err := synth.Synthesize(ctx, courses[i], courseReports)
		if err != nil {
			courses[i].SynthesisError, courses[i].SynthesisCause = describe(err), err
			continue
		}
		courses[i].Synthesis = synthesis
	}
	return Insights{GeneratedAt: now.UTC(), Courses: courses}
}

// Synthesize sends the course comments (never learner ids) and reads the model's JSON, retrying
// once because JSON modes return broken output now and then.
func (s *Synthesizer) Synthesize(ctx context.Context, course Course, reports []feedback.Report) (*Synthesis, error) {
	messages := []feedback.Message{{Role: "user", Content: commentsFor(course, reports)}}
	var lastErr error
	for range 2 {
		raw, err := s.model.Complete(ctx, fmt.Sprintf(synthesisPrompt, topicList()), messages)
		if err != nil {
			return nil, err
		}
		synthesis, err := parseSynthesis(raw)
		if err == nil {
			return synthesis, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

const synthesisPrompt = `You analyse student feedback about one online course for the course team.
Write in Spanish, concrete and brief. Use only what the comments say; never invent facts or numbers.
Answer ONLY with one valid json object, no markdown. Example:
{"headline": "Gusta el enfoque práctico, pero el entorno de Windows bloquea a varios alumnos", "improve": [{"title": "Arreglar la instalación en Windows", "detail": "Varios alumnos no consiguen arrancar el entorno y el foro no responde.", "topic": "tooling"}], "works": [{"title": "Labs muy prácticos", "detail": "Los ejercicios se valoran por ir al grano.", "topic": "exercises"}]}
Rules:
- "headline": one sentence with the main takeaway for the team.
- "improve": 0 to 5 actions, most impactful first (mentioned by more students or blocking them). Title of at most 8 words, starting with a verb. If the comments contain nothing to improve, return [].
- "works": 0 to 3 things to keep.
- Merge comments that say the same thing into one point.
- "topic": the closest of %s.`

func commentsFor(course Course, reports []feedback.Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Course: %q. %d conversations", course.CourseName, course.Reports)
	if course.AverageSatisfaction != nil {
		fmt.Fprintf(&b, ", average rating %.2f/5 from %d ratings", *course.AverageSatisfaction, course.Ratings)
	}
	b.WriteString(".\nComments (one per line: where, kind, topic, text):\n")
	kinds := []struct {
		name  string
		items func(feedback.Report) []feedback.Item
	}{
		{"expectation", func(r feedback.Report) []feedback.Item { return r.Expectations }},
		{"concern", func(r feedback.Report) []feedback.Item { return r.Concerns }},
		{"highlight", func(r feedback.Report) []feedback.Item { return r.Highlights }},
		{"pain point", func(r feedback.Report) []feedback.Item { return r.PainPoints }},
		{"suggestion", func(r feedback.Report) []feedback.Item { return r.Suggestions }},
	}
	for _, report := range reports {
		where := string(report.Moment)
		if report.ModuleName != "" || report.ModuleID != "" {
			where = "module " + strings.TrimSpace(report.ModuleName+" "+report.ModuleID)
		}
		for _, kind := range kinds {
			for _, item := range kind.items(report) {
				fmt.Fprintf(&b, "- [%s] [%s] [%s] %s\n", where, kind.name, item.Topic, item.Text)
			}
		}
	}
	return b.String()
}

func parseSynthesis(raw string) (*Synthesis, error) {
	text := strings.TrimSpace(raw)
	text = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(text, "```json"), "```"), "```")
	var synthesis Synthesis
	if err := json.Unmarshal([]byte(strings.TrimSpace(text)), &synthesis); err != nil {
		return nil, fmt.Errorf("%w: %v", errInvalidSynthesis, err)
	}
	synthesis.Headline = strings.TrimSpace(synthesis.Headline)
	if synthesis.Headline == "" {
		return nil, fmt.Errorf("%w: missing headline", errInvalidSynthesis)
	}
	for _, points := range []*[]Point{&synthesis.Improve, &synthesis.Works} {
		for i := range *points {
			if !slices.Contains(feedback.Topics, (*points)[i].Topic) {
				(*points)[i].Topic = feedback.TopicOther
			}
		}
	}
	return &synthesis, nil
}

func topicList() string {
	quoted := make([]string, len(feedback.Topics))
	for i, topic := range feedback.Topics {
		quoted[i] = fmt.Sprintf("%q", topic)
	}
	return strings.Join(quoted, ", ")
}

func hasComments(reports []feedback.Report) bool {
	for _, r := range reports {
		if len(r.Expectations)+len(r.Concerns)+len(r.Highlights)+len(r.PainPoints)+len(r.Suggestions) > 0 {
			return true
		}
	}
	return false
}
