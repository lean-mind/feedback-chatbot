// Package composition builds the storage adapters that the configuration asks for. It is the one
// place that knows every adapter, so the commands share it instead of each wiring the files by hand
// and the domain never learns which adapter is behind its ports.
package composition

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/config"
	"github.com/lean-mind/feedback-chatbot/server/internal/dashboard"
	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/insights"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage/csvfile"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage/notion"
)

// Stores are the two output ports the domain writes to and reads from.
type Stores struct {
	Reports feedback.ReportStore
	Events  feedback.EventStore
}

// Open builds the adapter chosen for each port.
func Open(settings config.Storage) (Stores, error) {
	var stores Stores
	var err error
	switch settings.Reports {
	case "jsonl":
		stores.Reports, err = storage.NewJSONLStore(filepath.Join(settings.DataDir, "reports.jsonl"))
	case "csv":
		stores.Reports, err = csvfile.NewReportStore(filepath.Join(settings.DataDir, "reports.csv"))
	case "notion":
		stores.Reports, err = openNotion(config.Notion{Token: settings.NotionToken, ReportsDatabase: settings.NotionReportsDatabase, BaseURL: settings.NotionBaseURL})
	default:
		err = fmt.Errorf("reports store %q is not available", settings.Reports)
	}
	if err != nil {
		return Stores{}, err
	}
	switch settings.Events {
	case "jsonl":
		stores.Events, err = storage.NewJSONLEventLog(filepath.Join(settings.DataDir, "events.jsonl"))
	case "csv":
		stores.Events, err = csvfile.NewEventLog(filepath.Join(settings.DataDir, "events.csv"))
	default:
		err = fmt.Errorf("events store %q is not available", settings.Events)
	}
	if err != nil {
		return Stores{}, err
	}
	return stores, nil
}

// UsesFiles says whether any chosen adapter keeps data in the data folder, which must then be
// writable.
func UsesFiles(settings config.Storage) bool {
	files := []string{"jsonl", "csv"}
	return slices.Contains(files, settings.Reports) || slices.Contains(files, settings.Events)
}

// openNotion builds the Notion adapter and checks the database right away, so a wrong token or a
// database without the expected columns stops the start instead of failing the first student.
func openNotion(settings config.Notion) (feedback.ReportStore, error) {
	store, err := notion.NewReportStore(notion.Options{
		Token: settings.Token, DatabaseID: settings.ReportsDatabase, BaseURL: settings.BaseURL,
	})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := store.Check(ctx); err != nil {
		return nil, err
	}
	return store, nil
}

// OpenDestination builds a place to export to. "jsonl" writes JSON Lines files into dir and refuses
// a folder that already has data, so a second export never duplicates events. "notion" takes the
// reports only. Either way it is the same port the server saves to.
func OpenDestination(kind, dir string, notionSettings config.Notion) (Stores, error) {
	switch kind {
	case "jsonl":
		for _, name := range []string{"reports.jsonl", "events.jsonl"} {
			if info, err := os.Stat(filepath.Join(dir, name)); err == nil && info.Size() > 0 {
				return Stores{}, fmt.Errorf("%s already has data: choose another folder (-out) so exports are never mixed", filepath.Join(dir, name))
			}
		}
		return Open(config.Storage{DataDir: dir, Reports: "jsonl", Events: "jsonl"})
	case "notion":
		reports, err := openNotion(notionSettings)
		if err != nil {
			return Stores{}, err
		}
		return Stores{Reports: reports}, nil
	default:
		return Stores{}, fmt.Errorf("export destination %q is not available", kind)
	}
}

// OpenPublisher builds the place the synthesized insights go: "dashboard" writes insights.json and
// dashboard.html into dir; "notion" keeps a Feedback subpage inside each course page of the Notion
// courses database, which is checked right away so a wrong setup stops the command before the
// model is asked anything.
func OpenPublisher(kind, dir string, notionSettings config.Notion) (insights.Publisher, error) {
	switch kind {
	case "dashboard":
		return dashboard.NewPublisher(dir), nil
	case "notion":
		publisher, err := notion.NewCoursePublisher(notion.Options{
			Token: notionSettings.Token, DatabaseID: notionSettings.CoursesDatabase, BaseURL: notionSettings.BaseURL,
		})
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := publisher.Check(ctx); err != nil {
			return nil, err
		}
		return publisher, nil
	default:
		return nil, fmt.Errorf("publisher %q is not available", kind)
	}
}
