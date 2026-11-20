package migrate

import (
	"context"
	"fmt"
	"sync"
)

// A MigrateFunc applies the schema migration to one database shard. It
// gives up and returns ctx.Err() once ctx is done.
type MigrateFunc func(ctx context.Context, shard string) error

// MigrateAll migrates every shard at the same time. If one shard fails,
// the deploy is aborted: the others are called off, and MigrateAll returns
// the failed shard's error as "shard <name>: <error>".
func MigrateAll(ctx context.Context, shards []string, migrate MigrateFunc) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg       sync.WaitGroup
		once     sync.Once
		firstErr error
	)
	for _, s := range shards {
		wg.Go(func() {
			if err := migrate(ctx, s); err != nil {
				// Only the first error is kept. The shards called off by
				// cancel() fail too, with context.Canceled, but always
				// later: they fail because of it. (errgroup.WithContext
				// does exactly this.)
				once.Do(func() {
					firstErr = fmt.Errorf("shard %s: %w", s, err)
					cancel()
				})
			}
		})
	}
	wg.Wait()
	return firstErr
}
