// Package composition builds the storage adapters that the configuration asks for. It is the one
// place that knows every adapter, so the commands share it instead of each wiring the files by hand
// and the domain never learns which adapter is behind its ports.
package composition

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/config"
	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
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
		stores.Reports, err = openNotion(settings)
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
func openNotion(settings config.Storage) (feedback.ReportStore, error) {
	store, err := notion.NewReportStore(notion.Options{
		Token: settings.NotionToken, DatabaseID: settings.NotionReportsDatabase, BaseURL: settings.NotionBaseURL,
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
