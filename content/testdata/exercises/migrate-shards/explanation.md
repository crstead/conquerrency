Every failing goroutine overwrites `firstErr`, so it holds the last error, not the first. The mutex makes each write safe, but it doesn't make the first one stick.

And after the first failure, the last error is almost always the wrong one. The failed shard records its error and calls `cancel()`. That wakes every other migration, and each returns `context.Canceled`. Each of those is an error too, so each takes the lock and overwrites `firstErr` with `shard <its name>: context canceled`. They can only fail after the real failure, because they fail because of it, so they always overwrite it.

Keep only the first error. The neatest way is a `sync.Once` around recording it and cancelling:

```go
if err := migrate(ctx, s); err != nil {
	once.Do(func() {
		firstErr = fmt.Errorf("shard %s: %w", s, err)
		cancel()
	})
}
```

`once.Do` runs its function once, and any other caller waits until it has finished, so `firstErr` is written once and safely. Checking `firstErr == nil` under the mutex works as well.

This is what `errgroup.WithContext` does inside, so replacing the hand-written code with `g, ctx := errgroup.WithContext(ctx)`, `g.Go` and `return g.Wait()` (wrapping the error in each function) is an equally good fix.

When the caller cancels, every migration fails with `context.Canceled`, and the first of them is recorded, so `MigrateAll` returns an error wrapping it, as it should. `wg.Wait` still waits for every migration, including the ones rolling back.

Tempting fixes that fail:

- Ignoring errors that are `context.Canceled`: a later real failure still overwrites the first, and when the caller cancels, every error is ignored and `MigrateAll` reports success for a migration that never finished.
- `if firstErr == nil { firstErr = ... }` without the lock: shards that fail at the same moment (all of them, when the caller cancels) read and write `firstErr` at the same time, which is a data race.

## Rubric
1. Every failing goroutine overwrites `firstErr`, and the shards called off by `cancel()` fail after the real failure (with `context.Canceled`), so the last error, a called-off shard's, is what gets reported.
2. Record only the first error, safely: `sync.Once` (or a nil check under the mutex) around recording it and cancelling, or use `errgroup.WithContext`, which does exactly that.
3. Dropping `context.Canceled` errors is wrong (a cancelled caller then gets `nil`, and a later failure still overwrites), and an unlocked first-error check is a data race between shards failing together.
