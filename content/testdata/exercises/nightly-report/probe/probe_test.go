package main

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/sync/errgroup"
)

// Every query succeeds, but save gets the group's context, which Wait has
// cancelled. Run under the race detector, this also shows that the writes
// to r and the reads after Wait don't race.
func TestRun(t *testing.T) {
	saved = Report{}
	err := buildReport(context.Background())
	if !errors.Is(err, context.Canceled) {
		t.Errorf("buildReport() = %v, want context.Canceled", err)
	}
	if saved != (Report{}) {
		t.Errorf("saved = %v, want nothing saved", saved)
	}
}

// Keeping the caller's ctx for save: the report is saved.
func TestSeparateGroupContextSaves(t *testing.T) {
	saved = Report{}
	ctx := context.Background()
	var r Report
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error { n, err := query(gctx, 1200); r.Sales = n; return err })
	g.Go(func() error { n, err := query(gctx, 35); r.Refunds = n; return err })
	g.Go(func() error { n, err := query(gctx, 80); r.Signups = n; return err })
	if err := g.Wait(); err != nil {
		t.Fatal(err)
	}
	if err := save(ctx, r); err != nil {
		t.Fatalf("save = %v", err)
	}
	if want := (Report{1200, 35, 80}); saved != want {
		t.Errorf("saved = %v, want %v", saved, want)
	}
}
