Write `RunAll(n, work)`: it calls `work(0)`, `work(1)`, …, `work(n-1)`, each in its own goroutine, all at the same time, and returns only once every call has returned.

- Start and track each goroutine with `sync.WaitGroup`'s `Go` method (Go 1.25), then `Wait`. No `go` statements, `Add` or `Done`.
- Every index is passed exactly once. `n` may be 0.
