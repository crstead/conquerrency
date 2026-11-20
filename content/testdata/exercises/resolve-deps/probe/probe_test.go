package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"testing"
	"testing/synctest"

	"golang.org/x/sync/errgroup"
)

var want = []string{"logging", "orm", "router", "sqldriver", "tls", "urlparse", "webapp"}

// With a limit of 8, no more than 7 visits ever exist, so g.Go never has
// to wait for a slot, and it works.
func TestLimitEightWorksHere(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got, err := resolve(context.Background(), "webapp", 8)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("resolve(limit 8) = %q, %v, want %q", got, err, want)
		}
	})
}

// resolveTryGo is the TryGo fix: when no slot is free, a visit does the
// work itself instead of waiting for one.
func resolveTryGo(ctx context.Context, root string, limit int) ([]string, error) {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(limit)
	var mu sync.Mutex
	seen := map[string]bool{root: true}
	var visit func(pkg string) error
	visit = func(pkg string) error {
		deps, err := fetchManifest(ctx, pkg)
		if err != nil {
			return fmt.Errorf("%s: %w", pkg, err)
		}
		for _, d := range deps {
			mu.Lock()
			isNew := !seen[d]
			seen[d] = true
			mu.Unlock()
			if isNew && !g.TryGo(func() error { return visit(d) }) {
				if err := visit(d); err != nil {
					return err
				}
			}
		}
		return nil
	}
	g.Go(func() error { return visit(root) })
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return slices.Sorted(maps.Keys(seen)), nil
}

func TestTryGoFixWorks(t *testing.T) {
	for _, limit := range []int{1, 2, 3} {
		synctest.Test(t, func(t *testing.T) {
			got, err := resolveTryGo(context.Background(), "webapp", limit)
			if err != nil || !slices.Equal(got, want) {
				t.Errorf("resolveTryGo(limit %d) = %q, %v, want %q", limit, got, err, want)
			}
		})
	}
}

// With a limit of 2, the visits of webapp and router hold both slots and
// each waits in g.Go for a free one: every goroutine is blocked, and
// synctest reports "deadlock: all goroutines in bubble are blocked".
func TestRunDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		resolve(context.Background(), "webapp", 2)
	})
}
