Write `Call(ctx, timeout, slow)`: it runs `slow()` and returns its result and error, unless `timeout` passes or `ctx` is done first; then it returns `0` and the error of the context that ended it (`context.DeadlineExceeded` for the timeout, `context.Canceled` if the caller's `ctx` was cancelled), without waiting for `slow`.

- `slow` takes no context and can't be interrupted, so run it in its own goroutine and `select` on its result and on the context's `Done()`.
- Make the deadline with `context.WithTimeout(ctx, timeout)`, derived from the caller's `ctx`, and `defer` its `cancel`. No `time.After` or timers of your own.
- When `Call` gives up, the abandoned goroutine must still be able to finish and exit once `slow` returns: it must never block for ever on sending a result nobody will receive.
