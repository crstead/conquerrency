`songs` reads a song every 50ms. `Intro` (50ms) goes through `onlyShort` to `run`; `Long Jam` (100ms) is too long and dropped; `Hook` (150ms) goes through. At 175ms the deadline passes while `songs` waits on its timer, so it takes the `ctx.Done()` case and returns.

But that `return` skips `close(out)`, which only runs if the loop finishes. `songs`'s output is never closed, so:

- `onlyShort` is blocked in `for s := range in`, waiting for a song or a close that never comes. It watches `ctx` only while sending, not while receiving: as a downstream stage it relies on its input being closed.
- `run` is blocked in `for s := range onlyShort(...)`, waiting for `onlyShort` to close its output, which it would only do after its own `range` ends.
- `songs` has returned.

No goroutine can make progress, so once the last timer has fired, the runtime stops the program with `fatal error: all goroutines are asleep - deadlock!`, and nothing is printed. In a server, where other goroutines keep running, the request would hang instead and leak both goroutines.

Watching `ctx` at every blocking step is half of a clean shutdown. The other half is that every stage closes its output however it stops, so the stage after it, and finally the consumer, see the end. Stopping on cancel without closing just moves the hang downstream.

The fix is `defer close(out)` at the top of `songs`'s goroutine, as `onlyShort` already does. Then at 175ms `songs` closes its output, `onlyShort`'s `range` ends and it closes its own, `run`'s loop ends, and the program prints `playlist: Intro, Hook`.

## Answer
It prints nothing and dies with `fatal error: all goroutines are asleep - deadlock!`.

- At 175ms `songs` sees `ctx.Done()` and returns without closing its output (`close(out)` only runs after a complete loop).
- `onlyShort` is blocked forever in `range in` and so never closes its output; `run` is blocked forever ranging over that.
- What's missing: a stage must close its output on every path, including cancellation, so the stages after it finish.
- Fix: `defer close(out)` in `songs`; it then prints `playlist: Intro, Hook`.

## Rubric
1. It deadlocks: the program prints nothing and the runtime reports that all goroutines are asleep.
2. On the deadline `songs` returns without closing its output, so `onlyShort` waits forever in `range in`, never closes its own output, and `run` waits forever ranging over it.
3. Every stage must close its output on every path, including cancel; with `defer close(out)` in `songs` the close propagates down the pipeline and it prints `playlist: Intro, Hook`.
