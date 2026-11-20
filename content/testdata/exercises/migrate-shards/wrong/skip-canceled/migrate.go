package migrate

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type MigrateFunc func(ctx context.Context, shard string) error

// Ignoring context.Canceled hides the called-off shards, but a later real
// failure still overwrites the first one, and when the caller cancels,
// every shard's error is ignored and MigrateAll reports success.
func MigrateAll(ctx context.Context, shards []string, migrate MigrateFunc) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	for _, s := range shards {
		wg.Go(func() {
			if err := migrate(ctx, s); err != nil {
				if errors.Is(err, context.Canceled) {
					return
				}
				mu.Lock()
				firstErr = fmt.Errorf("shard %s: %w", s, err)
				mu.Unlock()
				cancel()
			}
		})
	}
	wg.Wait()
	return firstErr
}
