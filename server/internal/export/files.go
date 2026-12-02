package export

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

// ReportLister and EventLister are the read sides of the stores: the export does not care
// whether the data comes from JSON Lines files or, later, from Postgres.
type ReportLister interface {
	List(ctx context.Context, courseID string) ([]feedback.Report, error)
}

type EventLister interface {
	ListEvents(ctx context.Context, courseID string) ([]feedback.Event, error)
}

// Result tells where the files went and how much they hold.
type Result struct {
	ReportsPath string
	EventsPath  string
	Reports     int
	Events      int
}

var courseNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// WriteFiles writes reports.csv and events.csv into dir (reports-<course>.csv and
// events-<course>.csv when a course is given), replacing earlier exports. Everything is read
// before anything is written, so a failure never leaves a half-updated pair of files.
// Files are 0640: they hold students' opinions.
func WriteFiles(ctx context.Context, reports ReportLister, events EventLister, dir, courseID string) (Result, error) {
	suffix := ""
	if courseID != "" {
		if !courseNamePattern.MatchString(courseID) {
			return Result{}, fmt.Errorf("course %q: use lowercase letters, digits and dashes", courseID)
		}
		suffix = "-" + courseID
	}
	reportRows, err := reports.List(ctx, courseID)
	if err != nil {
		return Result{}, fmt.Errorf("read reports: %w", err)
	}
	eventRows, err := events.ListEvents(ctx, courseID)
	if err != nil {
		return Result{}, fmt.Errorf("read events: %w", err)
	}

	var reportsCSV, eventsCSV bytes.Buffer
	if err := WriteReportsCSV(&reportsCSV, reportRows); err != nil {
		return Result{}, err
	}
	if err := WriteEventsCSV(&eventsCSV, eventRows); err != nil {
		return Result{}, err
	}

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return Result{}, fmt.Errorf("create export directory: %w", err)
	}
	result := Result{
		ReportsPath: filepath.Join(dir, "reports"+suffix+".csv"),
		EventsPath:  filepath.Join(dir, "events"+suffix+".csv"),
		Reports:     len(reportRows),
		Events:      len(eventRows),
	}
	if err := writeFile(result.ReportsPath, reportsCSV.Bytes()); err != nil {
		return Result{}, err
	}
	if err := writeFile(result.EventsPath, eventsCSV.Bytes()); err != nil {
		return Result{}, err
	}
	return result, nil
}

func writeFile(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0o640); err != nil {
		return fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}
	// WriteFile keeps the mode of an existing file; make sure replaced exports end up private too.
	return os.Chmod(path, 0o640)
}
