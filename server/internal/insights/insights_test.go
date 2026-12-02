package insights

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

func rating(n int) *int { return &n }

func sampleReports() []feedback.Report {
	return []feedback.Report{
		{ConversationID: "c1", LearnerID: "learner-secret-1", CourseID: "java", CourseName: "Agentes en Java",
			Moment: feedback.ModuleCompleted, ModuleID: "modelos", ModuleName: "Modelos", Satisfaction: rating(5),
			Sentiment:  "positive",
			Highlights: []feedback.Item{{Text: "Ejemplos claros", Topic: feedback.TopicExplanations}},
			PainPoints: []feedback.Item{{Text: "Lab 3 rápido", Topic: feedback.TopicPacing}}},
		{ConversationID: "c2", LearnerID: "learner-secret-2", CourseID: "java", CourseName: "Agentes en Java",
			Moment: feedback.ModuleCompleted, ModuleID: "modelos", ModuleName: "Modelos", Satisfaction: rating(4),
			Sentiment: "mixed",
			Concerns:  []feedback.Item{{Text: "Poco tiempo", Topic: feedback.TopicPacing}}},
		{ConversationID: "c3", LearnerID: "learner-secret-1", CourseID: "java", CourseName: "Agentes en Java",
			Moment: feedback.CourseStart, Sentiment: "positive"},
		{ConversationID: "c4", LearnerID: "learner-secret-3", CourseID: "go", CourseName: "Testing en Go",
			Moment: feedback.ModuleCompleted, ModuleID: "entorno", Satisfaction: rating(2), Sentiment: "negative",
			PainPoints:  []feedback.Item{{Text: "Falla en Windows", Topic: feedback.TopicTooling}},
			Suggestions: []feedback.Item{{Text: "Vídeo de instalación", Topic: feedback.TopicMedia}}},
	}
}

func sampleEvents() []feedback.Event {
	ev := func(t feedback.EventType, course, learner, conversation string) feedback.Event {
		return feedback.Event{Type: t, CourseID: course, LearnerID: learner, ConversationID: conversation}
	}
	return []feedback.Event{
		ev(feedback.EventInvitationShown, "java", "l1", ""),
		ev(feedback.EventInvitationShown, "java", "l2", ""),
		ev(feedback.EventInvitationShown, "java", "l2", ""),
		ev(feedback.EventChatOpened, "java", "l1", "c1"),
		ev(feedback.EventConversationStarted, "java", "l1", "c1"),
		ev(feedback.EventConversationCompleted, "java", "l1", "c1"),
		// A conversation that went on after closing records "completed" twice: count it once.
		ev(feedback.EventConversationCompleted, "java", "l1", "c1"),
		ev(feedback.EventInvitationShown, "python", "l9", ""),
	}
}

func TestComputeGivesNumbersPerCourseRankedBySatisfaction(t *testing.T) {
	courses := Compute(sampleReports(), sampleEvents())

	if len(courses) != 3 {
		t.Fatalf("courses = %d, want java, go and python (events only)", len(courses))
	}
	if courses[0].CourseID != "java" || courses[1].CourseID != "go" || courses[2].CourseID != "python" {
		t.Fatalf("order = %s, %s, %s; want best rated first and unrated last",
			courses[0].CourseID, courses[1].CourseID, courses[2].CourseID)
	}
	java := courses[0]
	if java.CourseName != "Agentes en Java" || java.Reports != 3 || java.Ratings != 2 {
		t.Fatalf("java = %+v", java)
	}
	if java.AverageSatisfaction == nil || *java.AverageSatisfaction != 4.5 {
		t.Fatalf("average = %v, want 4.5", java.AverageSatisfaction)
	}
	if got := java.Sentiment["positive"]; got != 2 {
		t.Fatalf("positive sentiment = %d, want 2", got)
	}
	if len(java.Problems) != 1 || java.Problems[0] != (TopicCount{Topic: feedback.TopicPacing, Count: 2}) {
		t.Fatalf("problems = %+v, want pacing counted from pain points and concerns", java.Problems)
	}
	if len(java.Strengths) != 1 || java.Strengths[0].Topic != feedback.TopicExplanations {
		t.Fatalf("strengths = %+v", java.Strengths)
	}
	if len(java.Modules) != 1 || java.Modules[0].ModuleName != "Modelos" || java.Modules[0].Ratings != 2 {
		t.Fatalf("modules = %+v", java.Modules)
	}
	// Learners: l1 and l2 from events plus the two learners of the java reports.
	want := Funnel{InvitationsShown: 3, ChatsOpened: 1, ConversationsStarted: 1, ConversationsCompleted: 1, Learners: 4}
	if java.Funnel != want {
		t.Fatalf("funnel = %+v, want %+v", java.Funnel, want)
	}
	if python := courses[2]; python.CourseName != "python" || python.AverageSatisfaction != nil {
		t.Fatalf("course without reports falls back to its id and has no average: %+v", python)
	}
	if goCourse := courses[1]; len(goCourse.Problems) != 2 {
		t.Fatalf("go problems = %+v, want tooling and media (suggestions point at problems too)", goCourse.Problems)
	}
}

func TestComputeRanksReliableAveragesBeforeOnesWithFewRatings(t *testing.T) {
	report := func(course string, score int) feedback.Report {
		return feedback.Report{ConversationID: course + fmt.Sprint(score), CourseID: course, Satisfaction: rating(score)}
	}
	reports := []feedback.Report{report("few", 5), report("few", 5)}
	for i := range MinRatings {
		reports = append(reports, report("many", 3+i%2))
	}
	courses := Compute(reports, nil)
	if courses[0].CourseID != "many" || courses[1].CourseID != "few" {
		t.Fatalf("order = %s, %s; a 5 from 2 ratings must not beat a reliable average", courses[0].CourseID, courses[1].CourseID)
	}
	if courses[0].FewRatings || !courses[1].FewRatings {
		t.Fatalf("FewRatings = %v / %v", courses[0].FewRatings, courses[1].FewRatings)
	}
}

type fakeModel struct {
	replies  []string
	err      error
	calls    int
	system   string
	messages []feedback.Message
}

func (m *fakeModel) Complete(_ context.Context, system string, messages []feedback.Message) (string, error) {
	m.calls++
	m.system, m.messages = system, messages
	if m.err != nil {
		return "", m.err
	}
	reply := m.replies[0]
	if len(m.replies) > 1 {
		m.replies = m.replies[1:]
	}
	return reply, nil
}

const goodSynthesis = `{"headline":"Gusta el enfoque práctico, pero el lab 3 va rápido",
 "improve":[{"title":"Bajar el ritmo del lab 3","detail":"Dos alumnos dicen que no les da tiempo.","topic":"pacing"}],
 "works":[{"title":"Ejemplos claros","detail":"Se valoran los ejemplos.","topic":"invented"}]}`

func TestSynthesizeAsksTheModelPerCourseWithoutLearnerIDs(t *testing.T) {
	model := &fakeModel{replies: []string{goodSynthesis}}
	reports := sampleReports()[:3]
	course := Compute(reports, nil)[0]

	synthesis, err := NewSynthesizer(model).Synthesize(context.Background(), course, reports)
	if err != nil {
		t.Fatal(err)
	}
	if synthesis.Headline == "" || len(synthesis.Improve) != 1 || synthesis.Improve[0].Topic != feedback.TopicPacing {
		t.Fatalf("synthesis = %+v", synthesis)
	}
	if synthesis.Works[0].Topic != feedback.TopicOther {
		t.Fatalf("unknown topic = %q, want other", synthesis.Works[0].Topic)
	}
	sent := model.system
	for _, m := range model.messages {
		sent += m.Content
	}
	if strings.Contains(sent, "learner-secret") {
		t.Fatal("learner ids must never reach the model")
	}
	for _, want := range []string{"Lab 3 rápido", "Poco tiempo", "Modelos", "Agentes en Java", "Spanish", `"media"`, `"tooling"`} {
		if !strings.Contains(sent, want) {
			t.Errorf("model input does not include %q", want)
		}
	}
}

func TestSynthesizeAcceptsACourseWithNothingToImprove(t *testing.T) {
	positive := `{"headline":"Los alumnos están encantados","improve":[],"works":[{"title":"Ejemplos claros","detail":"Se valoran.","topic":"explanations"}]}`
	model := &fakeModel{replies: []string{positive}}
	reports := []feedback.Report{{ConversationID: "c1", CourseID: "java", Highlights: []feedback.Item{{Text: "Ejemplos claros", Topic: feedback.TopicExplanations}}}}

	synthesis, err := NewSynthesizer(model).Synthesize(context.Background(), Compute(reports, nil)[0], reports)
	if err != nil {
		t.Fatalf("a course with only positive comments is valid: %v", err)
	}
	if len(synthesis.Improve) != 0 || len(synthesis.Works) != 1 {
		t.Fatalf("synthesis = %+v", synthesis)
	}
	if model.calls != 1 {
		t.Fatalf("calls = %d, an empty improve list is not a reason to retry", model.calls)
	}
	if !strings.Contains(model.system, `"improve": 0 to 5`) {
		t.Fatal("the prompt must allow an empty improve list when nothing needs improving")
	}
}

func TestSynthesizeRetriesOnceOnInvalidOutput(t *testing.T) {
	model := &fakeModel{replies: []string{"no es json", goodSynthesis}}
	reports := sampleReports()[:1]
	if _, err := NewSynthesizer(model).Synthesize(context.Background(), Compute(reports, nil)[0], reports); err != nil {
		t.Fatal(err)
	}
	if model.calls != 2 {
		t.Fatalf("calls = %d, want a retry", model.calls)
	}

	model = &fakeModel{replies: []string{"no es json"}}
	if _, err := NewSynthesizer(model).Synthesize(context.Background(), Compute(reports, nil)[0], reports); err == nil {
		t.Fatal("want an error after two invalid outputs")
	}
}

func TestBuildNeverExposesTheProviderError(t *testing.T) {
	model := &fakeModel{err: errors.New("401 Unauthorized request_id=abc123 Authentication Fails")}
	result := Build(context.Background(), sampleReports(), nil, NewSynthesizer(model), time.Now())

	for _, c := range result.Courses {
		if strings.Contains(c.SynthesisError, "request_id") || strings.Contains(c.SynthesisError, "401") {
			t.Fatalf("%s: raw provider error leaked into the data: %q", c.CourseID, c.SynthesisError)
		}
	}
	if result.Courses[0].SynthesisError != "El modelo no respondió. Revisa la clave y el saldo." {
		t.Fatalf("cause = %q", result.Courses[0].SynthesisError)
	}
	if result.Courses[0].SynthesisCause == nil || !strings.Contains(result.Courses[0].SynthesisCause.Error(), "request_id") {
		t.Fatal("the detail must stay available for the command to print on stderr")
	}

	invalid := Build(context.Background(), sampleReports()[:1], nil, NewSynthesizer(&fakeModel{replies: []string{"no es json"}}), time.Now())
	if got := invalid.Courses[0].SynthesisError; got != "El modelo devolvió una respuesta que no se pudo leer." {
		t.Fatalf("invalid output cause = %q", got)
	}
}

func TestOutcomeCountsCoursesThatNeededASynthesis(t *testing.T) {
	failing := Build(context.Background(), sampleReports(), sampleEvents(), NewSynthesizer(&fakeModel{err: errors.New("down")}), time.Now())
	if attempted, failed := failing.Outcome(); attempted != 2 || failed != 2 {
		t.Fatalf("outcome = %d attempted, %d failed; want 2 and 2 (python has no comments)", attempted, failed)
	}
	working := Build(context.Background(), sampleReports(), sampleEvents(), NewSynthesizer(&fakeModel{replies: []string{goodSynthesis}}), time.Now())
	if attempted, failed := working.Outcome(); attempted != 2 || failed != 0 {
		t.Fatalf("outcome = %d attempted, %d failed; want 2 and 0", attempted, failed)
	}
}

func TestBuildSkipsCoursesWithoutCommentsAndKeepsGoingOnErrors(t *testing.T) {
	model := &fakeModel{err: errors.New("upstream down")}
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

	result := Build(context.Background(), sampleReports(), sampleEvents(), NewSynthesizer(model), at)

	if !result.GeneratedAt.Equal(at) || len(result.Courses) != 3 {
		t.Fatalf("result = %+v", result)
	}
	if model.calls != 2 {
		t.Fatalf("model calls = %d, want one per course with comments (java, go)", model.calls)
	}
	for _, c := range result.Courses {
		if c.Synthesis != nil {
			t.Fatalf("%s: synthesis should be empty when the model fails", c.CourseID)
		}
	}
	if result.Courses[0].SynthesisError == "" || result.Courses[2].SynthesisError != "" {
		t.Fatalf("errors = %q / %q", result.Courses[0].SynthesisError, result.Courses[2].SynthesisError)
	}
}
