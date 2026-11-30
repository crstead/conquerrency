Line by line, with the backup asked after 50ms (`hedgeAfter`) or as soon as the primary fails:

- SKU-100: the primary answers at 5ms, before the hedge. The backup is never asked. `12.50 from primary`.
- SKU-200: the primary's cache is cold (1s). At 50ms the backup is asked and answers at 60ms: `4.10 from backup`. The primary loses.
- SKU-300: the backup is asked at 50ms, but the primary answers first, at 80ms: `99.00 from primary`. The backup loses.
- SKU-400: the primary fails at 5ms (a lock timeout), so the backup is asked at once and answers at 15ms: `0.75 from backup`. The primary's error was received, so nothing lost.

When `Price` returns, its deferred `cancel()` cancels `hctx`, and the loser's lookup gives up at once, as it should. Then the loser's goroutine tries to deliver its `context canceled` quote. `out` is unbuffered and `Price` has stopped receiving, so the send can't happen. The `select` is meant to have a way out, but it watches `ctx`, the caller's context, not `hctx`. In the invoicing job that's `context.Background()`, whose `Done()` is `nil`: that case can never be chosen. So the primary from SKU-200 and the backup from SKU-300 are blocked in that `select` for ever, and the job prints `goroutines: 3`: `main` and those two. (`hedge.Stop()` and `cancel()` don't start goroutines, and the timers leave nothing behind.)

`cancel()` doesn't help because cancelling a context only *tells* a goroutine to stop. The loser has heard and stopped its lookup, but it can only finish by getting out of its last blocking step, and that step watches the wrong context. In a job that prices millions of lines, every hedged line where one side loses leaves one goroutine behind, until the job runs out of memory.

In the price API the same code leaves goroutines for only as long as each request lasts. net/http cancels a request's context when the handler returns, so `ctx.Done()` closes, and the stuck losers take that case and finish. That's why it looked fine in the API and only breaks in the batch job, which is also why "the caller's context" is the wrong thing to rely on: how long it lives is up to the caller.

The fix: the losers' way out must be something that's certain to happen when `Price` returns. Either watch `hctx`, which the deferred `cancel()` closes on every return:

```go
case <-hctx.Done():
```

or give `out` room for both quotes, `make(chan quote, 2)`, so no send can block at all. (`hctx` is a child of `ctx`, so watching it covers the caller giving up as well.)

## Answer
It prints the four lines, `SKU-100: 12.50 from primary`, `SKU-200: 4.10 from backup`, `SKU-300: 99.00 from primary`, `SKU-400: 0.75 from backup`, then `goroutines: 3`.

- SKU-100 is answered by the primary before the hedge, and SKU-400's primary fails and its error is received, so neither leaves anything. In SKU-200 the backup (asked at 50ms) wins at 60ms, and in SKU-300 the primary wins at 80ms after the backup was asked: each has a loser.
- The losers, SKU-200's primary and SKU-300's backup, are blocked for ever in the `select` that sends on the unbuffered `out`: `Price` has returned and stopped receiving, and the other case watches the caller's `ctx`, which is `Background` and never done. That's 2 goroutines plus `main`.
- `cancel()` cancels `hctx`, which stops the losers' lookups, but their send doesn't watch `hctx`, so they can't get out.
- In the API the request's context is cancelled when the request ends, so the losers finish then: they're held only while the request lasts.
- Fix: select on `hctx.Done()` instead of `ctx.Done()` (or buffer `out` for both quotes), so a loser can always finish once `Price` returns.

## Rubric
1. It prints the four prices (12.50 and 99.00 from primary, 4.10 and 0.75 from backup) and `goroutines: 3`: `main` plus the two hedged lines' losers, SKU-200's primary and SKU-300's backup.
2. Each loser is blocked for ever in the `select` sending on unbuffered `out`: `Price` no longer receives, and the other case watches the caller's `ctx`, which is `Background` and never done. `cancel()` cancels `hctx`, which stops the lookup but not that send.
3. In the API it's held only until the request ends: the request's context is then cancelled, and the stuck losers take the `ctx.Done()` case and finish.
4. Fix: the send must give up on something certain to happen when `Price` returns: `hctx.Done()` (cancelled by the deferred `cancel()`), or a buffer with room for both quotes.
