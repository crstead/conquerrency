Write `Consume(ctx, in, handle)`: it receives values from `in` and calls `handle` on each, in order, until either `in` is closed, when it returns `nil`, or `ctx` is done (cancelled or past its deadline), when it returns `ctx.Err()`.

- Loop over a `select` with two cases: receive from `ctx.Done()`, and receive from `in` with `v, ok` to notice it closing. No `range` over `in`.
- While waiting for the next value it must notice cancellation at once, not only when another value arrives.
- `handle` runs in `Consume`'s own goroutine; start no goroutines.
