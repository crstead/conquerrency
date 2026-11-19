A `Log` hands audit entries to a background goroutine that writes them with `write`, so callers of `Add` don't wait for slow writes.

## Your task
There is a bug in `Log`. Fix it so that `Close` keeps its promise, and `Add` still doesn't wait for slow writes while fewer than `capacity` entries are queued.

## Requirements
- `New(capacity, write)` starts the writer; `capacity` is at least 1.
- `Add` may be called from several goroutines at once, but never after `Close`.
- While fewer than `capacity` entries are queued, `Add` returns without waiting for any write.
- Entries are written one at a time (calls to `write` never overlap), in the order they were added.
- `Close` is called once, after the last `Add`. **When `Close` returns, every added entry has been written**, so the caller can read whatever `write` wrote to straight away, without any locking.
- If nothing was added, `write` is never called.
