// Package evidence gathers read-only facts about an alert.
package evidence

import (
	"context"
	"fmt"
	"sync"
	"time"

	"pagewhy/internal/alert"
	"pagewhy/internal/redact"
)

// Item is one fact. The ID lets a diagnosis cite it and lets us check the citation.
type Item struct {
	ID      string `json:"id"`
	Source  string `json:"source"`
	Query   string `json:"query"`
	Content string `json:"content"`
}

// Collector is one place to look: Kubernetes, Prometheus or Loki.
type Collector interface {
	Name() string
	Collect(ctx context.Context, a alert.Alert) ([]Item, error)
}

// CollectAll asks every collector at the same time. One that fails or times out
// does not stop the others: during an incident, partial evidence beats none.
// The failures come back so that the report can say what is missing.
func CollectAll(ctx context.Context, a alert.Alert, cs []Collector, timeout time.Duration) ([]Item, []error) {
	type result struct {
		items []Item
		err   error
	}
	results := make([]result, len(cs))

	var wg sync.WaitGroup
	for i, c := range cs {
		wg.Go(func() {
			cctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			items, err := c.Collect(cctx, a)
			if err != nil {
				err = fmt.Errorf("%s: %w", c.Name(), err)
			}
			results[i] = result{items, err}
		})
	}
	wg.Wait()

	var all []Item
	var errs []error
	for _, r := range results {
		if r.err != nil {
			errs = append(errs, r.err)
		}
		all = append(all, r.items...)
	}
	for i := range all {
		all[i].ID = fmt.Sprintf("E%d", i+1)
		all[i].Content = redact.Secrets(all[i].Content)
	}
	return all, errs
}
