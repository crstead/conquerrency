Write a counting semaphore on a buffered channel: `New(n)` returns a `*Semaphore` that lets at most `n` holders in at once (`n` is at least 1).

- `Acquire` takes a slot, blocking while all `n` are taken; `Release` gives one back, letting exactly one blocked `Acquire` through.
- Every `Release` follows an `Acquire` of the same semaphore.
- Build it on a buffered channel alone: no `sync` or `sync/atomic`.
