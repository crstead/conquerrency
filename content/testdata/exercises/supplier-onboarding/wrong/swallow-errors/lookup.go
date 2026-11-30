package onboarding

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

// Company is a company's entry in the companies registry.
type Company struct {
	Number string
	Name   string
	Status string // "active", "dissolved", ...
}

// A Mirror is one mirror of the companies registry. Fetch returns the
// company registered under number. It gives up and returns ctx.Err() once
// ctx is done.
type Mirror struct {
	Name  string
	Fetch func(ctx context.Context, number string) (Company, error)
}

// errFound stops the group when a mirror has answered.
var errFound = errors.New("company found")

// Lookup asks every mirror at once for the company registered under
// number, and returns the first record that comes back.
func Lookup(ctx context.Context, number string, mirrors []Mirror) (Company, error) {
	g, ctx := errgroup.WithContext(ctx)

	var (
		mu    sync.Mutex
		found Company
	)
	for _, m := range mirrors {
		g.Go(func() error {
			c, err := m.Fetch(ctx, number)
			if err != nil {
				// A failure mustn't call off the others.
				return nil
			}
			mu.Lock()
			found = c
			mu.Unlock()
			// Returning an error cancels ctx, which calls off the other
			// mirrors: the first answer wins.
			return errFound
		})
	}

	if err := g.Wait(); !errors.Is(err, errFound) {
		return Company{}, fmt.Errorf("company %s: %w", number, err)
	}
	return found, nil
}
