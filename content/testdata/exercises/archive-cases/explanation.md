`Archive` makes the right context, `jobCtx`, cancelled with a cause either by the caller or by the first failure, but two of the goroutines it starts don't use it.

The copies get `ctx`, the caller's context, instead of `jobCtx`. When one copy fails, `fail` cancels `jobCtx`, but nothing in flight is watching `jobCtx`: the other workers' copies carry on until they finish by themselves, and `wg.Wait()` waits for them. A failure that should stop the run at once instead waits for the slowest copy. Passing `jobCtx` to `copyFolder` carries the cancel down to every copy.

The feeder sends each folder with a plain `todo <- t`. After a failure, every worker returns, and there is no one left to receive. The feeder blocks forever on its next send and never closes `todo`: a goroutine leak on every failed run with folders still to go. The same happens when the caller cancels. The send has to be a `select` on `todo <- t` and `<-jobCtx.Done()`.

It has to be `jobCtx`, not `ctx`: the caller's context may never be done, and a copy failure only cancels `jobCtx`. The workers' check of `jobCtx.Err()` stays; it keeps a worker that receives a folder at the moment of the failure from starting a new copy.

`context.Cause(jobCtx)` already returns the right error: the failure, wrapped with the folder name, when a copy failed first, and the caller's cause when its context was cancelled first (a child's cause is its parent's when the parent was cancelled first). When nothing went wrong it is `nil`, because the deferred `fail(nil)` hasn't run yet.

Tempting fixes that fail:

- Fixing only the feeder: nothing leaks, but `Archive` still waits for copies a failure should have cancelled.
- Fixing only the copies' context: the copies stop, but the feeder still blocks forever.
- Having the feeder watch the caller's `ctx`: that frees it when the caller cancels but not after a failed copy.

## Rubric
1. Each copy runs under the caller's `ctx` rather than `jobCtx`, so a failure cancels nothing in flight and `Archive` waits for the other copies to finish by themselves; they must get `jobCtx`.
2. Once the workers have returned, the feeder blocks forever on the unbuffered `todo <- t`, so it leaks; its send must be a `select` with `<-jobCtx.Done()`.
3. Watching the caller's `ctx` instead of `jobCtx` doesn't cover a failed copy, since only `jobCtx` is cancelled then; and `context.Cause(jobCtx)` returns the failure or the caller's cause.
