Write a `Resource` whose `Close` is safe to call any number of times, from any number of goroutines: `New(cleanup)` returns an open one, `Done()` returns a channel that is closed once the resource is closed, and `Close()` closes it.

- The first `Close` calls `cleanup`, then closes the `Done` channel, and returns whatever `cleanup` returned. `cleanup` is called exactly once, and the channel closed exactly once, however many `Close` calls there are.
- Every other `Close` returns `ErrClosed`. One that arrives while the first is still running waits for it to finish before returning, so when any `Close` returns, `cleanup` has returned and `Done` is closed.
- Use a `sync.Once` and its `Do`. No mutex, no atomics, and no `recover` to swallow the panic of a second `close`.
- `Done` returns the same channel every time, made in `New`.
