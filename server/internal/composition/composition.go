// Package composition builds the storage adapters that the configuration asks for. It is the one
// place that knows every adapter, so the commands share it instead of each wiring the files by hand
// and the domain never learns which adapter is behind its ports.
package composition

import (
	"fmt"
	"path/filepath"

	"github.com/lean-mind/feedback-chatbot/server/internal/config"
	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage"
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
	default:
		err = fmt.Errorf("reports store %q is not available", settings.Reports)
	}
	if err != nil {
		return Stores{}, err
	}
	switch settings.Events {
	case "jsonl":
		stores.Events, err = storage.NewJSONLEventLog(filepath.Join(settings.DataDir, "events.jsonl"))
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
	return settings.Reports == "jsonl" || settings.Events == "jsonl"
}
