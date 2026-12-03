package insights

import "context"

// Publisher is the output port of the synthesis: where the insights of every course end up. The
// dashboard page and Notion are two adapters of it. It returns the lines to tell the person (where
// the result is, what was skipped), so each adapter says it in its own terms.
type Publisher interface {
	Publish(ctx context.Context, result Insights) ([]string, error)
}
