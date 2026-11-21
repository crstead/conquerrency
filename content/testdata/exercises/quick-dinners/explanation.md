`recipes` reads a recipe every 50ms. `Omelette` (50ms) goes through `onlyQuick` to `run`; `Lasagne` (100ms) takes too long and is dropped; `Stir-fry` (150ms) goes through. At 175ms the deadline passes while `recipes` waits on its timer, so it takes the `ctx.Done()` case and returns.

But that `return` skips `close(out)`, which only runs if the loop finishes. `recipes`'s output is never closed, so:

- `onlyQuick` is blocked in `for s := range in`, waiting for a recipe or a close that never comes. It watches `ctx` only while sending, not while receiving: as a downstream stage it relies on its input being closed.
- `run` is blocked in `for s := range onlyQuick(...)`, waiting for `onlyQuick` to close its output, which it would only do after its own `range` ends.
- `recipes` has returned.

No goroutine can make progress, so once the last timer has fired, the runtime stops the program with `fatal error: all goroutines are asleep - deadlock!`, and nothing is printed. In a server, where other goroutines keep running, the request would hang instead and leak both goroutines.

Watching `ctx` at every blocking step is half of a clean shutdown. The other half is that every stage closes its output however it stops, so the stage after it, and finally the consumer, see the end. Stopping on cancel without closing just moves the hang downstream.

The fix is `defer close(out)` at the top of `recipes`'s goroutine, as `onlyQuick` already does. Then at 175ms `recipes` closes its output, `onlyQuick`'s `range` ends and it closes its own, `run`'s loop ends, and the program prints `tonight: Omelette, Stir-fry`.

## Answer
It prints nothing and dies with `fatal error: all goroutines are asleep - deadlock!`.

- At 175ms `recipes` sees `ctx.Done()` and returns without closing its output (`close(out)` only runs after a complete loop).
- `onlyQuick` is blocked forever in `range in` and so never closes its output; `run` is blocked forever ranging over that.
- What's missing: a stage must close its output on every path, including cancellation, so the stages after it finish.
- Fix: `defer close(out)` in `recipes`; it then prints `tonight: Omelette, Stir-fry`.

## Rubric
1. It deadlocks: the program prints nothing and the runtime reports that all goroutines are asleep.
2. On the deadline `recipes` returns without closing its output, so `onlyQuick` waits forever in `range in`, never closes its own output, and `run` waits forever ranging over it.
3. Every stage must close its output on every path, including cancel; with `defer close(out)` in `recipes` the close propagates down the pipeline and it prints `tonight: Omelette, Stir-fry`.
