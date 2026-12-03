package dashboardjob

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

const goodSynthesis = `{"headline":"Gusta el enfoque práctico",
 "improve":[{"title":"Bajar el ritmo","detail":"Poco tiempo.","topic":"pacing"}],
 "works":[{"title":"Ejemplos claros","detail":"Se valoran.","topic":"explanations"}]}`

func rating(n int) *int { return &n }

type fakeSource struct {
	reports []feedback.Report
	events  []feedback.Event
	err     error
}

func (s *fakeSource) Reports(context.Context, string) ([]feedback.Report, error) {
	return s.reports, s.err
}

func (s *fakeSource) Events(context.Context, string) ([]feedback.Event, error) {
	return s.events, s.err
}

// fakeModel answers with reply, or fails with err. When gate is set it waits for it to close, so a
// test can hold a run open.
type fakeModel struct {
	mu    sync.Mutex
	reply string
	err   error
	gate  chan struct{}
	calls int
}

func (m *fakeModel) Complete(ctx context.Context, _ string, _ []feedback.Message) (string, error) {
	m.mu.Lock()
	m.calls++
	reply, err, gate := m.reply, m.err, m.gate
	m.mu.Unlock()
	if gate != nil {
		select {
		case <-gate:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return reply, err
}

func (m *fakeModel) set(reply string, err error) {
	m.mu.Lock()
	m.reply, m.err = reply, err
	m.mu.Unlock()
}

func commentedReports() []feedback.Report {
	return []feedback.Report{{
		ConversationID: "c1", LearnerID: "learner-secret-1", CourseID: "agentes-java", CourseName: "Agentes en Java",
		Moment: feedback.ModuleCompleted, ModuleID: "modelos", Satisfaction: rating(5), Sentiment: "positive",
		PainPoints: []feedback.Item{{Text: "Lab 3 rápido", Topic: feedback.TopicPacing}},
	}}
}

func newJob(t *testing.T, source *fakeSource, model *fakeModel) (*Job, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "dashboard")
	return New(source, model, dir, time.Now), dir
}

func run(t *testing.T, job *Job) {
	t.Helper()
	if !job.Start() {
		t.Fatal("Start returned false, want a new run")
	}
	job.Wait()
}

func TestNothingGeneratedYet(t *testing.T) {
	job, _ := newJob(t, &fakeSource{}, &fakeModel{})

	if state, _, _ := job.Status(); state != StateNone {
		t.Fatalf("state = %q, want %q", state, StateNone)
	}
	if _, err := job.Page(); !errors.Is(err, ErrNoDashboard) {
		t.Fatalf("Page error = %v, want ErrNoDashboard", err)
	}
}

func TestARunPublishesThePageAndReportsReady(t *testing.T) {
	job, dir := newJob(t, &fakeSource{reports: commentedReports()}, &fakeModel{reply: goodSynthesis})

	run(t, job)

	state, generatedAt, failure := job.Status()
	if state != StateReady || failure != "" || generatedAt.IsZero() {
		t.Fatalf("status = %q, %v, %q; want ready with a date and no failure", state, generatedAt, failure)
	}
	page, err := job.Page()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), "Agentes en Java") || !strings.Contains(string(page), "Gusta el enfoque práctico") {
		t.Fatalf("page lacks the course or its synthesis:\n%s", page)
	}
	if strings.Contains(string(page), "learner-secret-1") {
		t.Fatal("the page must never carry a learner id")
	}
	info, err := os.Stat(filepath.Join(dir, "dashboard.html"))
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("dashboard.html mode = %v (%v), want 0640: it holds student feedback", info, err)
	}
}

func TestOnlyOneRunAtATime(t *testing.T) {
	model := &fakeModel{reply: goodSynthesis, gate: make(chan struct{})}
	job, _ := newJob(t, &fakeSource{reports: commentedReports()}, model)

	if !job.Start() {
		t.Fatal("the first Start must begin a run")
	}
	if state, _, _ := job.Status(); state != StateRunning {
		t.Fatalf("state = %q, want %q", state, StateRunning)
	}
	if job.Start() {
		t.Fatal("a second Start during a run must not begin another one: each costs model calls")
	}
	close(model.gate)
	job.Wait()

	if model.calls != 1 {
		t.Fatalf("model calls = %d, want 1", model.calls)
	}
	if !job.Start() {
		t.Fatal("once the run ended a new one can start")
	}
	job.Wait()
}

func TestWithoutFeedbackItFailsAndSaysWhy(t *testing.T) {
	model := &fakeModel{reply: goodSynthesis}
	job, _ := newJob(t, &fakeSource{}, model)

	run(t, job)

	if state, _, failure := job.Status(); state != StateFailed || failure != "no-feedback" {
		t.Fatalf("status = %q, %q; want failed / no-feedback", state, failure)
	}
	if model.calls != 0 {
		t.Fatalf("model calls = %d: with no feedback the model must not be asked (it costs money)", model.calls)
	}
	if _, err := job.Page(); !errors.Is(err, ErrNoDashboard) {
		t.Fatalf("Page error = %v, want ErrNoDashboard", err)
	}
}

func TestWhenNoCourseCanBeSynthesisedTheOldPageStays(t *testing.T) {
	model := &fakeModel{reply: goodSynthesis}
	job, _ := newJob(t, &fakeSource{reports: commentedReports()}, model)
	run(t, job)
	before, err := job.Page()
	if err != nil {
		t.Fatal(err)
	}

	model.set("", errors.New("deepseek down"))
	run(t, job)

	state, _, failure := job.Status()
	if state != StateFailed || failure != "synthesis-failed" {
		t.Fatalf("status = %q, %q; want failed / synthesis-failed", state, failure)
	}
	if strings.Contains(failure, "deepseek") {
		t.Fatal("the failure code must not leak the model error")
	}
	after, err := job.Page()
	if err != nil || string(after) != string(before) {
		t.Fatalf("the previous page must stay untouched (err %v)", err)
	}
}

func TestAPageFromAnEarlierRunIsReadyAfterARestart(t *testing.T) {
	source, model := &fakeSource{reports: commentedReports()}, &fakeModel{reply: goodSynthesis}
	first, dir := newJob(t, source, model)
	run(t, first)

	restarted := New(source, model, dir, time.Now)

	if state, generatedAt, _ := restarted.Status(); state != StateReady || generatedAt.IsZero() {
		t.Fatalf("status = %q, %v; a page saved before the restart must still be ready", state, generatedAt)
	}
	if _, err := restarted.Page(); err != nil {
		t.Fatal(err)
	}
}

func TestAFailedReadOfTheDataIsAnInternalFailure(t *testing.T) {
	job, _ := newJob(t, &fakeSource{err: errors.New("disk")}, &fakeModel{reply: goodSynthesis})

	run(t, job)

	if state, _, failure := job.Status(); state != StateFailed || failure != "internal" {
		t.Fatalf("status = %q, %q; want failed / internal", state, failure)
	}
}
