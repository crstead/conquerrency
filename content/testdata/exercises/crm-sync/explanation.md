`SyncAll` hands `ctx` down to `syncPage`, which hands it to each `pushWithRetry` goroutine, but there the chain breaks in two places.

First, each push gets `context.WithTimeout(context.Background(), pushTimeout)`. A context made from `Background` has no parent to hear from, so cancelling the import never reaches a push in flight: it runs to the end, or to its own 5s limit. The fix is to derive the per-push context from the caller's: `context.WithTimeout(ctx, pushTimeout)`. A derived context is done when *either* its own timeout passes *or* its parent is done, so the limit is added to the caller's cancellation instead of replacing it, and a deadline on `ctx` that's sooner than 5s wins.

Second, the wait between tries is `time.Sleep(backoff)`, a blocking step that can't be interrupted. It becomes `select { case <-time.After(backoff): case <-ctx.Done(): return ctx.Err() }`.

With both fixed, one detail is left: a push that failed *because* `ctx` was cancelled would still count as a failed try and go round the loop again. Checking `ctx.Err()` after a failed push, and returning it, stops a cancelled sync from retrying at all. Each goroutine then returns `ctx.Err()`, `errors.Join` keeps them visible to `errors.Is`, and `SyncAll` returns before the next page.

In the example test, the starter's pushes finish at 3s as if nothing happened, and the next page starts too, so `SyncAll` returns `nil` at 6s.

Tempting fixes that fail:

- Deriving the push context from `ctx` but keeping `time.Sleep`: the push stops at the cancel, but the goroutine then sleeps through each backoff and retries with an already-cancelled context, so `SyncAll` returns seconds late.
- Fixing the backoff and checking `ctx.Err()` before each push, but keeping `Background`: a push that's already running never hears the cancel.

## Rubric
1. Each push's context is made from `context.Background()`, which cuts it off from the caller's `ctx`: a cancel or deadline never reaches a push in flight. It must be `context.WithTimeout(ctx, pushTimeout)`, which is done when either its own limit or its parent is.
2. The backoff `time.Sleep` is a blocking step that ignores `ctx`; it must be a `select` on the timer and `<-ctx.Done()`.
3. After a push fails, `ctx.Err()` must be checked so a push that failed because of the cancel isn't retried; fixing only one of the two blocking steps still leaves `SyncAll` returning late.
