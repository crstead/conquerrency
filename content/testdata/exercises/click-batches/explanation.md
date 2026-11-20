Clicks arrive every 40ms. Clicks 1–3 (by 120ms) make a batch, uploaded at 140ms: `uploaded [1 2 3]`. Clicks 4–6 (by 240ms) make the next, uploaded at 260ms: `uploaded [4 5 6]`. Click 7 arrives at 280ms, and `batch` holds `[7]`.

At 300ms the service cancels. All three stages are waiting in a `select` with a `<-ctx.Done()` case:

- `source` is waiting for its next tick (due at 320ms). It takes `ctx.Done()`, returns and closes `clicks`.
- `upload` is idle, waiting for a batch. It takes `ctx.Done()` and returns.
- `batch` is waiting for a click. It takes `ctx.Done()` too, and goes to flush `[7]` with a plain `out <- b`.

Closing `Done` wakes every goroutine waiting on it, and each one's `select` has already chosen that case. So `upload` has returned by the time `batch` tries to flush, and nothing will ever receive from `batches` again. The flush blocks forever.

`run` is in `wg.Wait()`, waiting for `batch` to finish, which it never will. Every goroutine is now blocked, so the runtime stops the program with `fatal error: all goroutines are asleep - deadlock!`. `shut down cleanly` is never printed, and click 7 is never uploaded. In a real service, with other goroutines running, the shutdown would just hang.

The comment's intention is right; the problem is that every stage stops on the same signal at the same moment. A stage that keeps working after the cancel (flushing) needs a stage after it that is still listening, and here it isn't.

Making the flush a `select` with `<-ctx.Done()` removes the hang: `ctx` is already done, so the `select` returns immediately. But then the flush never happens: the program prints the two batches and `shut down cleanly`, and click 7 is silently dropped. That's the usual trade-off of cancelling every stage at once: prompt, but anything in flight is lost.

To shut down without losing work, cancel only the *source* and let the closes drain the rest:

- `source` stops on `ctx.Done()` and closes `clicks`, as now.
- `batch` doesn't watch `ctx`: it ranges over `clicks` until it's closed, then flushes the partial batch and closes `batches`.
- `upload` doesn't watch `ctx` either: it ranges over `batches` until it's closed.

Then at 300ms the source stops, `batch` flushes `[7]`, `upload` uploads it and returns, and the program prints `uploaded [1 2 3]`, `uploaded [4 5 6]`, `uploaded [7]` and `shut down cleanly`. Each stage stops when its input ends, not when the signal arrives.

## Answer
It prints `uploaded [1 2 3]` and `uploaded [4 5 6]`, then dies with `fatal error: all goroutines are asleep - deadlock!`; `shut down cleanly` is never printed.

- At 300ms `source` is waiting for its next tick, `batch` holds `[7]` and is waiting for a click, and `upload` is idle; all three are in a `select` on `ctx.Done()`.
- The cancel wakes all three on that case: `source` returns and closes `clicks`, `upload` returns, and `batch` blocks forever on its flush `out <- b`, because `upload` has gone.
- `run` waits in `wg.Wait()` for `batch` forever: deadlock. Click 7 is never uploaded.
- A flush that `select`s on `ctx.Done()` doesn't hang, but drops `[7]`: it prints the two batches and `shut down cleanly`.
- To lose nothing, only the source watches `ctx`; `batch` and `upload` range over their inputs until they're closed, so `[7]` is flushed and uploaded, then `shut down cleanly`.

## Rubric
1. It prints `uploaded [1 2 3]` and `uploaded [4 5 6]`, then deadlocks (all goroutines asleep) without printing `shut down cleanly`.
2. The cancel wakes every stage on its `ctx.Done()` case at once: `upload` returns, so `batch`'s plain flush send of `[7]` has no receiver and blocks forever, and `run` waits for it forever in `wg.Wait()`; click 7 is never uploaded.
3. Making the flush watch `ctx` ends the hang, but since `ctx` is already done it drops `[7]`: the program prints the two batches and `shut down cleanly`.
4. To shut down without losing work, cancel only the source and let the closes drain the pipeline: `batch` and `upload` range over their inputs until closed, so `batch` flushes `[7]` on the close and `upload` uploads it.
