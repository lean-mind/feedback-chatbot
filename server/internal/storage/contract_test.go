package storage

import (
	"path/filepath"
	"testing"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage/storagetest"
)

func TestJSONLStoreFollowsTheReportContract(t *testing.T) {
	storagetest.RunReportStore(t, func(t *testing.T) feedback.ReportStore {
		store, err := NewJSONLStore(filepath.Join(t.TempDir(), "reports.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		return store
	})
}

func TestJSONLEventLogFollowsTheEventContract(t *testing.T) {
	storagetest.RunEventStore(t, func(t *testing.T) feedback.EventStore {
		log, err := NewJSONLEventLog(filepath.Join(t.TempDir(), "events.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		return log
	})
}
