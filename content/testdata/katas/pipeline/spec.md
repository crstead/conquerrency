Write the three stages of a pipeline, `Sum(ctx, Square(ctx, Source(ctx, nums)))`, connected by channels.

- `Source(ctx, nums)` returns a channel and starts a goroutine that sends each of `nums` on it in order, then closes it.
- `Square(ctx, in)` returns a channel and starts a goroutine that receives each value from `in` and sends its square, in order; it closes its output once `in` is closed.
- `Sum(ctx, in)` runs in the caller: it receives from `in` until `in` is closed and returns the total and nil.
- Each stage owns its output channel: it makes it unbuffered, and its goroutine closes it (`defer close`) on every way out.
- Cancellation: once `ctx` is done, `Source` and `Square` stop at the send they're waiting on, close their output and end, so nothing downstream waits for ever and no goroutine is left behind; they never send after that. `Square` may keep receiving from `in` while it waits for a value, since `in` is closed upstream when `ctx` is done. `Sum`, which may be given a channel that is never closed, returns 0 and `ctx.Err()` if `ctx` is done before `in` is closed.
