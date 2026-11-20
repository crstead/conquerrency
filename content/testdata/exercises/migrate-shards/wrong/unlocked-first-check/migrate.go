package migrate

import (
	"context"
	"fmt"
	"sync"
)

type MigrateFunc func(ctx context.Context, shard string) error

// Keeps the first error, but checks and sets it without a lock: shards that
// fail at the same time (for example when the caller cancels) race on it.
func MigrateAll(ctx context.Context, shards []string, migrate MigrateFunc) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg       sync.WaitGroup
		firstErr error
	)
	for _, s := range shards {
		wg.Go(func() {
			if err := migrate(ctx, s); err != nil {
				if firstErr == nil {
					firstErr = fmt.Errorf("shard %s: %w", s, err)
				}
				cancel()
			}
		})
	}
	wg.Wait()
	return firstErr
}
