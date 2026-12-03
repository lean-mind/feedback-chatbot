// Package seed generates believable sample feedback (reports and usage events of three courses)
// so the dashboard can be seen without real students. Everything is made up and reproducible from
// a seed number. It writes through the same storage adapters the server uses.
package seed

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage"
)

const days = 30

type module struct{ id, name string }

type line struct {
	topic feedback.Topic
	text  string
}

// profile describes one fake course: who takes it, how they rate it and what they say.
type profile struct {
	id, name      string
	modules       []module
	learners      int
	conversations int
	ratings       []int // picked at random; a missing rating is a conversation without one
	unrated       float64
	pain          []line
	highlights    []line
	suggestions   []line
	concerns      []line
	expectations  []line
	level         []string
}

var profiles = []profile{
	{
		id: "agentes-java", name: "Agentes de IA con Java",
		modules:  []module{{"introduccion", "Introducción"}, {"herramientas", "Herramientas y MCP"}, {"memoria", "Memoria y contexto"}, {"evaluacion", "Evaluación de agentes"}},
		learners: 40, conversations: 26,
		ratings: []int{5, 5, 4, 5, 4, 3, 5, 4, 5, 4}, unrated: 0.1,
		pain: []line{
			{feedback.TopicPacing, "El módulo de herramientas va demasiado rápido y no da tiempo a practicar."},
			{feedback.TopicPacing, "Se salta de un tema a otro sin pausa."},
			{feedback.TopicTooling, "Configurar el entorno de Java me llevó una tarde entera."},
			{feedback.TopicDifficulty, "Faltan prerrequisitos: hay que saber streams antes de empezar."},
		},
		highlights: []line{
			{feedback.TopicExercises, "Los labs son muy prácticos y se ve el resultado enseguida."},
			{feedback.TopicExplanations, "Los ejemplos de código están muy bien explicados."},
			{feedback.TopicApplicability, "Lo puedo aplicar directamente en mi trabajo."},
			{feedback.TopicContent, "El contenido está muy actualizado."},
		},
		suggestions: []line{
			{feedback.TopicExercises, "Añadiría un lab final que junte todo lo visto."},
			{feedback.TopicSupport, "Me gustaría un canal donde resolver dudas más rápido."},
		},
		concerns:     []line{{feedback.TopicApplicability, "No sé si esto escala a un proyecto grande."}},
		expectations: []line{{feedback.TopicContent, "Esperaba aprender a evaluar agentes de forma sistemática."}},
		level:        []string{"intermediate", "intermediate", "advanced", "beginner"},
	},
	{
		id: "python-datos", name: "Python para análisis de datos",
		modules:  []module{{"fundamentos", "Fundamentos"}, {"pandas", "Pandas"}},
		learners: 30, conversations: 16,
		ratings: []int{3, 4, 2, 3, 4, 3, 2, 4}, unrated: 0.2,
		pain: []line{
			{feedback.TopicTooling, "En Windows la instalación falla y no hay una guía clara."},
			{feedback.TopicTooling, "No consigo arrancar el entorno virtual."},
			{feedback.TopicSupport, "Las preguntas del foro tardan días en responderse."},
			{feedback.TopicMedia, "El audio de algunos vídeos se oye muy bajo."},
			{feedback.TopicDifficulty, "El módulo de pandas es un salto grande desde los fundamentos."},
		},
		highlights: []line{
			{feedback.TopicContent, "Los datasets de ejemplo son interesantes."},
			{feedback.TopicExplanations, "Las explicaciones de pandas son claras."},
		},
		suggestions: []line{
			{feedback.TopicTooling, "Una imagen de Docker lista para usar evitaría los problemas de instalación."},
			{feedback.TopicMedia, "Subtítulos en los vídeos, por favor."},
		},
		concerns:     []line{{feedback.TopicDifficulty, "Me da miedo no llegar al nivel del módulo avanzado."}},
		expectations: []line{{feedback.TopicApplicability, "Quería poder analizar los datos de mi empresa al terminar."}},
		level:        []string{"beginner", "beginner", "intermediate"},
	},
	{
		id: "go-backend", name: "Backend con Go",
		modules:  []module{{"http", "Servidores HTTP"}},
		learners: 8, conversations: 4,
		ratings: []int{4, 5}, unrated: 0.5,
		pain: []line{
			{feedback.TopicExercises, "Faltan ejercicios sobre concurrencia."},
		},
		highlights: []line{
			{feedback.TopicContent, "Un curso corto y directo."},
			{feedback.TopicExplanations, "Muy buen ritmo y explicaciones."},
		},
		suggestions:  []line{{feedback.TopicContent, "Ampliaría el tema de bases de datos."}},
		expectations: []line{{feedback.TopicContent, "Esperaba ver más sobre testing."}},
		level:        []string{"intermediate", "advanced"},
	},
}

// Generate returns the reports and events of the sample courses, relative to now. The same seed
// always gives the same data.
func Generate(now time.Time, seed uint64) ([]feedback.Report, []feedback.Event) {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	var reports []feedback.Report
	var events []feedback.Event
	for _, course := range profiles {
		learners := make([]string, course.learners)
		for i := range learners {
			learners[i] = uuid(rng)
		}
		ratingsLeft := append([]int(nil), course.ratings...)
		for i, learner := range learners {
			base := now.Add(-time.Duration(rng.IntN(days*24*60)) * time.Minute)
			moment, mod := pickMoment(rng, course)
			events = append(events, event(feedback.EventInvitationShown, course, learner, moment, mod, "", base))
			if i >= course.conversations {
				if rng.Float64() < 0.3 {
					events = append(events, event(feedback.EventInvitationDismissed, course, learner, moment, mod, "", base.Add(20*time.Second)))
				}
				continue
			}
			conversation := uuid(rng)
			events = append(events,
				event(feedback.EventChatOpened, course, learner, moment, mod, "", base.Add(time.Minute)),
				event(feedback.EventConversationStarted, course, learner, moment, mod, conversation, base.Add(2*time.Minute)))
			if rng.Float64() < 0.15 {
				continue // the student left before finishing: started, never completed
			}
			end := base.Add(time.Duration(5+rng.IntN(6)) * time.Minute)
			events = append(events, event(feedback.EventConversationCompleted, course, learner, moment, mod, conversation, end))
			reports = append(reports, report(rng, course, learner, conversation, moment, mod, end, &ratingsLeft))
		}
	}
	return reports, events
}

func pickMoment(rng *rand.Rand, course profile) (feedback.Moment, module) {
	switch roll := rng.Float64(); {
	case roll < 0.15:
		return feedback.CourseStart, module{}
	case roll < 0.85:
		return feedback.ModuleCompleted, course.modules[rng.IntN(len(course.modules))]
	default:
		return feedback.OpenConversation, module{}
	}
}

func event(kind feedback.EventType, course profile, learner string, moment feedback.Moment, mod module, conversation string, at time.Time) feedback.Event {
	return feedback.Event{OccurredAt: at, Type: kind, CourseID: course.id, LearnerID: learner, Moment: moment, ModuleID: mod.id, ConversationID: conversation}
}

func report(rng *rand.Rand, course profile, learner, conversation string, moment feedback.Moment, mod module, at time.Time, ratingsLeft *[]int) feedback.Report {
	r := feedback.Report{
		ReceivedAt: at, ConversationID: conversation, LearnerID: learner,
		CourseID: course.id, CourseName: course.name, Moment: moment, ModuleID: mod.id, ModuleName: mod.name,
		Expectations: []feedback.Item{}, Concerns: []feedback.Item{}, Highlights: []feedback.Item{},
		PainPoints: []feedback.Item{}, Suggestions: []feedback.Item{},
		ExperienceLevel: course.level[rng.IntN(len(course.level))],
	}
	r.Expectations = pick(rng, course.expectations, 0.3)
	r.Concerns = pick(rng, course.concerns, 0.3)
	r.Highlights = pick(rng, course.highlights, 0.6)
	r.PainPoints = pick(rng, course.pain, 0.6)
	r.Suggestions = pick(rng, course.suggestions, 0.4)
	if len(*ratingsLeft) > 0 && rng.Float64() >= course.unrated {
		i := rng.IntN(len(*ratingsLeft))
		value := (*ratingsLeft)[i]
		r.Satisfaction = &value
		*ratingsLeft = append((*ratingsLeft)[:i], (*ratingsLeft)[i+1:]...)
	}
	if !r.HasContent() {
		r.Highlights = pick(rng, course.highlights, 1)
	}
	switch {
	case len(r.PainPoints)+len(r.Concerns) > len(r.Highlights)+1:
		r.Sentiment = "negative"
	case len(r.PainPoints)+len(r.Concerns) > 0 && len(r.Highlights) > 0:
		r.Sentiment = "mixed"
	case len(r.Highlights) > 0:
		r.Sentiment = "positive"
	default:
		r.Sentiment = "neutral"
	}
	r.Summary = "Conversación de ejemplo generada por cmd/seed."
	return r
}

// pick returns up to two lines of the list, each with the given chance (at least one when the
// chance is 1).
func pick(rng *rand.Rand, lines []line, chance float64) []feedback.Item {
	items := []feedback.Item{}
	for _, index := range rng.Perm(len(lines)) {
		if len(items) == 2 {
			break
		}
		if rng.Float64() < chance {
			items = append(items, feedback.Item{Text: lines[index].text, Topic: lines[index].topic})
		}
	}
	return items
}

func uuid(rng *rand.Rand) string {
	var b [16]byte
	for i := range b {
		b[i] = byte(rng.IntN(256))
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Summary says what was written.
type Summary struct {
	Courses, Reports, Events int
	// Replaced is true when untouched sample data of an earlier run was overwritten.
	Replaced bool
}

// markerFile records how much sample data a run wrote. Only data that still matches it is known to
// be pure sample data, so only that data may be replaced.
const markerFile = ".sample-data.json"

type marker struct{ Reports, Events int }

// Populate writes the sample data into dir. A folder that holds sample data nobody has touched
// since (same number of reports and events as the run wrote) is refreshed. Any other data, even
// with one line more, is never overwritten or mixed with made-up data: it may belong to students.
func Populate(ctx context.Context, dir string, now time.Time, seed uint64) (Summary, error) {
	reportsPath, eventsPath := filepath.Join(dir, "reports.jsonl"), filepath.Join(dir, "events.jsonl")
	replaced := false
	for _, path := range []string{reportsPath, eventsPath} {
		if info, err := os.Stat(path); err == nil && info.Size() > 0 {
			if !isUntouchedSample(dir) {
				return Summary{}, fmt.Errorf("%s already has data, and sample data is never mixed with it.\nUse another folder: `npm run seed -- -data .data/demo` (with make: `make seed ARGS=\"-data .data/demo\"`), then `npm run synthesize -- -data .data/demo` or `npm run export -- -data .data/demo`", path)
			}
			replaced = true
		}
	}
	if replaced {
		for _, path := range []string{reportsPath, eventsPath} {
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return Summary{}, err
			}
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Summary{}, err
	}
	store, err := storage.NewJSONLStore(reportsPath)
	if err != nil {
		return Summary{}, err
	}
	log, err := storage.NewJSONLEventLog(eventsPath)
	if err != nil {
		return Summary{}, err
	}
	reports, events := Generate(now, seed)
	var failures []error
	for _, report := range reports {
		failures = append(failures, store.Save(ctx, report))
	}
	for _, e := range events {
		failures = append(failures, log.SaveEvent(ctx, e))
	}
	if err := errors.Join(failures...); err != nil {
		return Summary{}, err
	}
	written, err := json.Marshal(marker{Reports: len(reports), Events: len(events)})
	if err != nil {
		return Summary{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, markerFile), written, 0o600); err != nil {
		return Summary{}, err
	}
	return Summary{Courses: len(profiles), Reports: len(reports), Events: len(events), Replaced: replaced}, nil
}

// isUntouchedSample says whether the folder holds exactly the sample data an earlier run wrote.
func isUntouchedSample(dir string) bool {
	raw, err := os.ReadFile(filepath.Join(dir, markerFile))
	if err != nil {
		return false
	}
	var written marker
	if json.Unmarshal(raw, &written) != nil {
		return false
	}
	return countLines(filepath.Join(dir, "reports.jsonl")) == written.Reports &&
		countLines(filepath.Join(dir, "events.jsonl")) == written.Events
}

// countLines counts the records of a JSON Lines file; a missing file has none, an unreadable one
// counts as -1 so it never matches a marker.
func countLines(path string) int {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	if err != nil {
		return -1
	}
	return bytes.Count(raw, []byte("\n"))
}
