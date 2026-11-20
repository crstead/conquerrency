package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

type Report struct {
	Sales, Refunds, Signups int
}

// query stands in for a database query that takes 10ms and gives up if
// ctx is done first.
func query(ctx context.Context, result int) (int, error) {
	select {
	case <-time.After(10 * time.Millisecond):
		return result, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

// saved is the last report stored.
var saved Report

// save stores the report. Like any database client, it won't start work
// for a context that is already done.
func save(ctx context.Context, r Report) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	saved = r
	return nil
}

// buildReport queries the three figures at the same time and saves them.
// If any query fails, the others are called off.
func buildReport(ctx context.Context) error {
	var r Report
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		n, err := query(ctx, 1200)
		r.Sales = n
		return err
	})
	g.Go(func() error {
		n, err := query(ctx, 35)
		r.Refunds = n
		return err
	})
	g.Go(func() error {
		n, err := query(ctx, 80)
		r.Signups = n
		return err
	})
	if err := g.Wait(); err != nil {
		return fmt.Errorf("querying figures: %w", err)
	}
	return save(ctx, r)
}

func main() {
	if err := buildReport(context.Background()); err != nil {
		fmt.Println("report not saved:", err)
		return
	}
	fmt.Println("report saved:", saved)
}
