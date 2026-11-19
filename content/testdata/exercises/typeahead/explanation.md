`Suggest` stops receiving from `out` in two ways: when the deadline passes, and when it has `n` suggestions. Either way, nothing tells the source goroutines.

A source goroutine that still has suggestions to send blocks on `out <- s`, an unbuffered send whose only receiver has returned. It blocks forever, so it never reaches `wg.Done()`. The goroutine waiting in `wg.Wait()` to close `out` is stuck too: every early return leaks the unsent sources and the closer.

The senders need to hear that `Suggest` has gone, on every path out. Derive a context with `ctx, cancel := context.WithCancel(ctx)` and `defer cancel()`, and make each send a `select` between `out <- s` and `<-ctx.Done()`, returning on the second.

Once a sender returns, it calls `wg.Done()`, so the closer finishes too. The caller's deadline still reaches the derived context, so `Suggest` still gives up on time.

Tempting fixes that fail:

- Selecting on the caller's `ctx` without deriving one: it fixes the deadline case the example test shows, but not returning with `n` suggestions. The caller's context may never be done, so those senders still block forever.
- A non-blocking send (`select` with `default`): nothing blocks, but a suggestion is dropped whenever `Suggest` isn't waiting at that exact moment, for example while it appends the previous one. Which ones are lost depends on scheduling and GOMAXPROCS, so results come back short.
- A buffer of one per source: each source can send many suggestions, so once the buffer is full the next send blocks, as before. No fixed size is right.
- Draining `out` before returning: nothing leaks, but `Suggest` now waits for the slowest source, so neither `n` nor the deadline makes it return early.

## Rubric
1. When `Suggest` returns early, on the deadline or with `n` suggestions, a source with suggestions left blocks forever on its unbuffered send, so it never calls `wg.Done()` and the closer stuck in `wg.Wait()` leaks too.
2. Each send must be a `select` on the send and on the `Done` channel of a context that `Suggest` itself cancels (`context.WithCancel` and `defer cancel()`), so the senders are released however it returns.
3. Selecting on the caller's context alone misses the return with `n` suggestions; a send with `default` loses suggestions depending on scheduling; a fixed buffer only delays the block; draining waits for the slowest source.
