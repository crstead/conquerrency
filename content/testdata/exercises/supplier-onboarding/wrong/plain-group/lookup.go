package onboarding

import (
	"context"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

type Company struct {
	Number string
	Name   string
	Status string
}

type Mirror struct {
	Name  string
	Fetch func(ctx context.Context, number string) (Company, error)
}

// A plain group doesn't cancel on errors, and the first answer cancels the
// rest; but Wait keeps only the first error, so when every mirror fails
// the others' reasons are lost.
func Lookup(ctx context.Context, number string, mirrors []Mirror) (Company, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		g     errgroup.Group
		once  sync.Once
		found Company
		ok    bool
	)
	for _, m := range mirrors {
		g.Go(func() error {
			c, err := m.Fetch(ctx, number)
			if err != nil {
				return fmt.Errorf("%s: %w", m.Name, err)
			}
			once.Do(func() {
				found, ok = c, true
				cancel()
			})
			return nil
		})
	}
	err := g.Wait()
	if ok {
		return found, nil
	}
	return Company{}, fmt.Errorf("company %s: %w", number, err)
}
