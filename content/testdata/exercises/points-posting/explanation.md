The three posts start, then the program sends itself SIGTERM. `signal.NotifyContext` cancels `ctx` on the signal, so `<-ctx.Done()` returns and the first line is `SIGTERM: waiting for posts in progress`. Then `wg.Wait()` waits for the posts, but they were given the same `ctx`. Each post is waiting on its 200ms ledger write in a `select` that also watches `ctx.Done()`, and that case is now ready, so every post gives up at once and rolls back. The three result lines are `rolled back (context canceled)`.

So the program waits for its work, but only after it has already told that work to stop. One context is doing two jobs here:

- **Intake**: "stop starting new work". That's what the signal should end.
- **Work**: "abandon what you're doing". That should end only at a deadline, if the work in progress hasn't finished by then.

Cancelling both at the first signal turns a deploy into an abort: every store in progress has to be posted again, and with a less careful ledger a half-done write could be left behind.

The fix gives the work a context of its own, not cancelled by the signal, with a deadline that starts when the signal arrives:

```go
workCtx, cancelWork := context.WithCancel(context.WithoutCancel(ctx))
defer cancelWork()
... post(workCtx, s) ...

<-ctx.Done()                                 // SIGTERM: stop taking new stores
timer := time.AfterFunc(20*time.Second, cancelWork) // but give up on stragglers after 20s
defer timer.Stop()
wg.Wait()
```

`context.WithoutCancel` keeps `ctx`'s values but not its cancellation (`context.Background()` would do here too). The 20s is chosen to be inside the orchestrator's grace period, so a post that hangs is cancelled before the container is killed. With the fix all three posts finish their 200ms writes, and it prints the first line, then `store-12: posted`, `store-31: posted`, `store-47: posted`.

## Answer
It prints `SIGTERM: waiting for posts in progress` and then `rolled back (context canceled)` for each of the three stores.

- SIGTERM cancels `ctx`, and the posts were given that same `ctx`, so each post's `select` sees `ctx.Done()` and rolls back at once; `wg.Wait()` then only waits for three rollbacks.
- Stopping intake and cancelling the work in progress need different signals: the work should be cancelled only if it hasn't finished by a deadline.
- Fix: run the posts under a context that the signal doesn't cancel (`context.WithoutCancel(ctx)` or `context.Background()`, with a cancel func), and on SIGTERM start a deadline (`time.AfterFunc(20*time.Second, cancelWork)`, shorter than the grace period) before `wg.Wait()`. It then prints the first line and `posted` for all three stores.

## Rubric
1. It prints `SIGTERM: waiting for posts in progress`, then `rolled back (context canceled)` for each store.
2. The posts run under the signal's own context, so SIGTERM cancels the work in progress as well as intake; `wg.Wait()` only waits for the rollbacks, so nothing in progress is finished.
3. Fix: give the posts a context that the signal doesn't cancel, and on SIGTERM cancel it only after a deadline shorter than the grace period; then all three print `posted`.
