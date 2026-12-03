package export

import (
	"context"
	"fmt"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

// Source is where Copy reads from. Either side may be nil when it is not needed.
type Source struct {
	Reports ReportLister
	Events  EventLister
}

// Destination is where Copy writes to: the same ports the server uses to keep its data. A nil side
// receives nothing.
type Destination struct {
	Reports feedback.ReportStore
	Events  feedback.EventStore
}

// Counts says how much was copied.
type Counts struct{ Reports, Events int }

// Copy reads reports and events from the source and saves them, in order, into the destination.
// Saving a report again replaces it in every adapter, so copying twice to the same place does not
// duplicate reports. It stops at the first failure and names which item failed without echoing its
// content, which is student text. progress, when given, is called after each item.
func Copy(ctx context.Context, from Source, to Destination, courseID string, progress func(kind string, done, total int)) (Counts, error) {
	if _, err := courseSuffix(courseID); err != nil {
		return Counts{}, err
	}
	var counts Counts
	if to.Reports != nil && from.Reports != nil {
		reports, err := from.Reports.List(ctx, courseID)
		if err != nil {
			return counts, fmt.Errorf("read reports: %w", err)
		}
		for i, report := range reports {
			if err := ctx.Err(); err != nil {
				return counts, err
			}
			if err := to.Reports.Save(ctx, report); err != nil {
				return counts, fmt.Errorf("save report %d of %d: %w", i+1, len(reports), err)
			}
			counts.Reports++
			if progress != nil {
				progress("reports", i+1, len(reports))
			}
		}
	}
	if to.Events != nil && from.Events != nil {
		events, err := from.Events.ListEvents(ctx, courseID)
		if err != nil {
			return counts, fmt.Errorf("read events: %w", err)
		}
		for i, event := range events {
			if err := ctx.Err(); err != nil {
				return counts, err
			}
			if err := to.Events.SaveEvent(ctx, event); err != nil {
				return counts, fmt.Errorf("save event %d of %d: %w", i+1, len(events), err)
			}
			counts.Events++
			if progress != nil {
				progress("events", i+1, len(events))
			}
		}
	}
	return counts, nil
}
