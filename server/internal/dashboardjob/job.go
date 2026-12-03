// Package dashboardjob lets an operator ask the running server for a fresh dashboard: it reads the
// feedback, asks the model for the synthesis and saves the page, all in the background because the
// model calls take minutes. Only one run happens at a time, and a failed run never replaces the
// last good page.
package dashboardjob

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/dashboard"
	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/insights"
)

// What Status reports.
const (
	StateNone    = "none"    // no page yet and nothing running
	StateRunning = "running" // a run is in progress
	StateReady   = "ready"   // the last run worked, or a page from an earlier run exists
	StateFailed  = "failed"  // the last run failed; the previous page, if any, is kept
)

// runTimeout bounds one run: a model call per course can be slow.
const runTimeout = 10 * time.Minute

// ErrNoDashboard means no page has been generated yet. It wraps fs.ErrNotExist so the HTTP adapter
// can recognise it without importing this package.
var ErrNoDashboard = fmt.Errorf("no dashboard has been generated yet: %w", fs.ErrNotExist)

// Source is where the feedback is read from. *feedback.Service satisfies it.
type Source interface {
	Reports(ctx context.Context, courseID string) ([]feedback.Report, error)
	Events(ctx context.Context, courseID string) ([]feedback.Event, error)
}

type Job struct {
	source    Source
	synth     *insights.Synthesizer
	publisher *dashboard.Publisher
	page      string
	now       func() time.Time

	// fileMu keeps a reader from seeing a page that is being written.
	fileMu sync.RWMutex

	mu      sync.Mutex
	running bool
	failure string
	doneAt  time.Time
	wg      sync.WaitGroup
}

// New builds a job that saves insights.json and dashboard.html in dir.
func New(source Source, model feedback.LanguageModel, dir string, now func() time.Time) *Job {
	return &Job{
		source:    source,
		synth:     insights.NewSynthesizer(model),
		publisher: dashboard.NewPublisher(dir),
		page:      filepath.Join(dir, "dashboard.html"),
		now:       now,
	}
}

// Start begins a run in the background. It returns false, doing nothing, when one is already going.
func (j *Job) Start() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.running {
		return false
	}
	j.running = true
	j.wg.Add(1)
	go j.run()
	return true
}

// Wait blocks until the run in progress, if any, ends.
func (j *Job) Wait() { j.wg.Wait() }

// Status says what the job is doing. failure is a short code, never text from the model or the
// students; generatedAt is when the current page was written (zero when there is none).
func (j *Job) Status() (state string, generatedAt time.Time, failure string) {
	j.mu.Lock()
	running, failure, doneAt := j.running, j.failure, j.doneAt
	j.mu.Unlock()

	if doneAt.IsZero() {
		if info, err := os.Stat(j.page); err == nil {
			doneAt = info.ModTime()
		}
	}
	switch {
	case running:
		return StateRunning, doneAt, ""
	case failure != "":
		return StateFailed, doneAt, failure
	case !doneAt.IsZero():
		return StateReady, doneAt, ""
	default:
		return StateNone, time.Time{}, ""
	}
}

// Page returns the last dashboard.html, or ErrNoDashboard.
func (j *Job) Page() ([]byte, error) {
	j.fileMu.RLock()
	defer j.fileMu.RUnlock()
	page, err := os.ReadFile(j.page)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoDashboard
	}
	return page, err
}

func (j *Job) run() {
	defer j.wg.Done()
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()

	failure, err := j.build(ctx)
	if err != nil {
		slog.Warn("dashboard refresh failed", "reason", failure, "error", err)
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	j.running = false
	j.failure = failure
	if failure == "" {
		j.doneAt = j.now()
	}
}

// build runs one refresh. On failure it returns the short code to show and the cause to log.
func (j *Job) build(ctx context.Context) (string, error) {
	reports, err := j.source.Reports(ctx, "")
	if err != nil {
		return "internal", err
	}
	events, err := j.source.Events(ctx, "")
	if err != nil {
		return "internal", err
	}
	if len(reports) == 0 && len(events) == 0 {
		return "no-feedback", errors.New("there is no feedback to synthesise")
	}

	result := insights.Build(ctx, reports, events, j.synth, j.now())
	if attempted, failed := result.Outcome(); attempted > 0 && failed == attempted {
		return "synthesis-failed", errors.New("no course could be synthesised")
	}

	j.fileMu.Lock()
	defer j.fileMu.Unlock()
	if _, err := j.publisher.Publish(ctx, result); err != nil {
		return "internal", err
	}
	return "", nil
}
