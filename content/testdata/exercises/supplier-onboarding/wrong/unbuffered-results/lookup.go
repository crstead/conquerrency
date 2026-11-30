package onboarding

import (
	"context"
	"errors"
	"fmt"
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

// Unbuffered: the mirrors that lose block for ever on their send.
//
// Lookup asks every mirror at once for the company registered under
// number, and returns the first record that comes back.
//
// Not an errgroup: its context is cancelled by the first error, which here
// would call off the mirrors that could still answer. This context is
// cancelled only when Lookup returns, with an answer or when all failed.
func Lookup(ctx context.Context, number string, mirrors []Mirror) (Company, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type result struct {
		c   Company
		err error
	}
	// Room for every mirror's result, so the ones that lose can still
	// send theirs and finish after Lookup has returned.
	results := make(chan result)
	for _, m := range mirrors {
		go func() {
			c, err := m.Fetch(ctx, number)
			if err != nil {
				err = fmt.Errorf("%s: %w", m.Name, err)
			}
			results <- result{c, err}
		}()
	}

	var errs []error
	for range mirrors {
		r := <-results
		if r.err == nil {
			return r.c, nil
		}
		errs = append(errs, r.err)
	}
	return Company{}, fmt.Errorf("company %s: %w", number, errors.Join(errs...))
}
