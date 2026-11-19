Write `Start(n, work)`: it starts `n` goroutines, where goroutine `i` calls `work(i)` over and over, and returns a `stop` function.

- Signal the stop by closing a single `done` channel (`chan struct{}`) that every goroutine watches; no sends on it, and nothing else carrying the signal (no flags, atomics or context).
- Each goroutine checks `done` before every call to `work` and returns as soon as it sees it closed. A call already in progress is allowed to finish.
- `stop` is called exactly once. It returns only once every goroutine has returned, so no `work` call is running or starts after it. `n` may be 0.
