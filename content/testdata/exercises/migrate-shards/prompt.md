A deploy applies a schema migration to every database shard at the same time with `MigrateAll`. If any shard fails, the deploy is aborted and the on-call engineer needs to know which shard to look at.

## Your task
When a shard fails, `MigrateAll` reports some other shard, with `context canceled`, instead of the one that failed. Fix it so it meets the requirements below.

## Requirements
- Every shard is migrated at the same time. If they all succeed, `MigrateAll` returns `nil`.
- **When a shard fails, `MigrateAll` returns that shard's error**, as `shard <name>: <error>`, wrapping the original. If several fail, it's the first to fail.
- When a shard fails, the migrations still running are called off.
- `MigrateAll` returns only once every migration has returned, including those still rolling back after being called off.
- If the caller's `ctx` is cancelled first, the migrations are called off and `MigrateAll` returns an error wrapping `ctx.Err()`.
