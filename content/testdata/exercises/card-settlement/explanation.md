The two quick payments settle at 10ms and are recorded straight away. At 50ms `run` closes the audit trail, "so no entry is lost": `Close` closes `done`, the writer returns (nothing is waiting to be written at that moment) and `Close` returns. Then `pool.Shutdown` waits for the three slow payments.

They settle at 100ms, and each then calls `audit.Record`, which sends on the unbuffered `entries`. The only goroutine that ever received from it has gone, so each send blocks for ever. The settlement goroutines never return, `wg.Wait` never returns, and at 350ms the deadline runs out: `Shutdown` cancels the pool's context and returns `context deadline exceeded`. Cancelling doesn't help: the goroutines aren't waiting on the context any more, they're stuck in the send. So it prints:

```
audit entries written: 2
shutdown: context deadline exceeded
settlements still running: 3
```

The three goroutines (and the one waiting on the `WaitGroup` for `Shutdown`) are leaked: they will never finish. In the real service the process then exits under them. For the regulator, three payments were **settled with the card network but have no audit entry**: the money moved, and the trail doesn't show it. Worse, the shutdown looks like it was just slow (a deadline), not broken.

Every part here is reasonable on its own; the **order** is wrong. A component must be shut down only after everything that uses it has stopped. The pool produces audit entries, so it depends on the audit trail, and shutdown goes in reverse order of dependency: stop and drain the producers first, then close what they write to.

```go
err := pool.Shutdown(ctx) // drain the settlements; each records its entry
audit.Close()             // then nothing can call Record any more
```

With that order, it prints `audit entries written: 5`, `shutdown: <nil>` and `settlements still running: 0`. (A `Record` that `select`s on `done` too would stop the hang, but it would drop the entries silently; it hides the wrong order rather than fixing it.)

## Answer
It prints `audit entries written: 2`, `shutdown: context deadline exceeded`, `settlements still running: 3`.

- The audit trail is closed first: its writer goroutine returns at 50ms. When the three slow payments settle at 100ms, each blocks for ever in `Record`, sending on the unbuffered `entries` that nothing receives from any more.
- So `wg.Wait` never returns and `Shutdown` hits the deadline; cancelling the context doesn't reach goroutines blocked in a send. The three goroutines are leaked and never finish.
- Three payments were settled with the card network but have no audit entry.
- Fix: shut down in reverse order of dependency: `pool.Shutdown(ctx)` first, then `audit.Close()`. It then prints 5, `<nil>` and 0.

## Rubric
1. It prints `audit entries written: 2`, `shutdown: context deadline exceeded`, `settlements still running: 3`.
2. The audit writer has already stopped when the slow settlements finish, so each blocks for ever sending its entry; `wg.Wait` never returns, `Shutdown` times out, and the cancel can't reach goroutines stuck in a send: they leak.
3. Three settled payments have no audit entry.
4. Fix the order: drain the pool (the producers of entries) first, then close the audit trail; it then prints 5, `<nil>` and 0.
