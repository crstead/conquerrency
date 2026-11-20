`Watch`'s goroutine has two blocking steps: `time.Sleep(every)` and `out <- s`. Neither watches `ctx`. The loop only checks `ctx.Err()` between them, and a check can't interrupt a step that's already blocked.

In the example test, the page reads `scan 1`, then stops reading. At 2s the goroutine polls again and blocks on `out <- "scan 2"`, an unbuffered send that now has no receiver. The page cancels at 2.5s, but the goroutine is parked on the send and never gets back to its `ctx.Err()` check: it blocks forever and `out` is never closed. A leak, once per page that closes while a status is waiting to be read.

The sleep has the milder version of the same problem: if `ctx` is cancelled during it, nothing happens until the interval is over, so with a long interval the channel closes long after the page went away.

Every blocking step has to wait on `ctx.Done()` as well, in a `select`:

- the wait becomes `select { case <-time.After(every): case <-ctx.Done(): return }` (or a `time.Ticker`);
- the send becomes `select { case out <- s: case <-ctx.Done(): return }`.

The `defer close(out)` then runs as soon as `ctx` is done, wherever the goroutine was waiting.

Tempting fixes that fail:

- Selecting on the send only: nothing leaks, but the sleep still runs to the end, so the channel closes up to an interval late.
- Selecting on the wait only: the abandoned send still blocks forever.
- Checking `ctx.Err()` again just before the send: the page can stop reading after the check, and then the send blocks as before.

## Rubric
1. After the page stops reading, the next changed status blocks forever on the unbuffered send `out <- s`; the `ctx.Err()` check only runs between steps, so cancelling can't reach a goroutine already blocked, and it leaks without closing `out`.
2. Every blocking step must also wait on `ctx.Done()`: both the send and the sleep become a `select` with a `<-ctx.Done()` case that returns, so the channel closes at once.
3. Fixing only one of the two steps fails: a plain sleep closes the channel up to an interval late, and a plain send still leaks; an extra `ctx.Err()` check before the send doesn't help.
