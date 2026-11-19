`return` inside a `range` over a channel just stops receiving. Nothing tells the sender. `candidates` has already moved on to its next ID and is blocked on `out <- n`, an unbuffered send that needs a receiver, and the only receiver has returned.

It never reaches `close(out)` or the end of its loop: every call to `FirstFree` or `Free` that finds its answer before the end of the range leaks one goroutine.

The generator needs a way to hear that its consumer has gone. Give it a `context.Context` (or a `done` channel) and make each send a `select` between the send and `<-ctx.Done()`, returning (and so closing `out`) on the second.

Each consumer creates the context with `context.WithCancel` and `defer cancel()`, so however it returns, the generator is released from the send it is blocked in. Closing `done` works the same way, because a receive from a closed channel is always ready.

Tempting fixes that fail:

- Buffering `out`: the generator fills the buffer and then blocks on the next send, exactly as before. No fixed buffer is big enough for a range that can be as large as `int`.
- Draining the rest of the channel before returning: the generator does finish, but only after sending every remaining ID in the range, which for a huge range never ends in practice.
- Checking `ctx.Err()` before each plain send: the generator can already be blocked in the send when the context is cancelled, and nothing wakes it.

## Rubric
1. Returning from the `range` stops receiving but doesn't tell `candidates`, which is left blocked forever on its next unbuffered send, so every early return leaks the generator goroutine.
2. The generator must be told to stop: each send becomes a `select` on the send and on `ctx.Done()` (or a `done` channel), and each consumer cancels (`defer cancel()` or `defer close(done)`) on every path out.
3. A buffer only delays the block and draining means generating the whole range, so neither works when the range can be huge; a cancellation check that isn't in the same `select` as the send can miss a consumer that has already gone.
