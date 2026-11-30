Write `RunAll(n, work)`: it calls `work(0)`, `work(1)`, …, `work(n-1)`, each in its own goroutine, all at the same time, and returns only once every call has returned.

- Start each goroutine with a `go` statement and wait with a `sync.WaitGroup`, using `Add`, `Done` and `Wait` (not `WaitGroup.Go`: that's the next Drill).
- Every index is passed exactly once. `n` may be 0.
