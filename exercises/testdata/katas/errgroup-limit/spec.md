Write `ForEach(ctx, items, limit, f)` with `golang.org/x/sync/errgroup`: it calls `f(ctx, item)` for every item, each in its own goroutine, with at most `limit` (at least 1) running at once, and returns the first error, or nil.

- Bound the goroutines with the group's `SetLimit`: no `go` statements, semaphores or channels of your own. 10 one-second calls with a `limit` of 3 take 4 seconds.
- Use `errgroup.WithContext` and pass its context to `f`, so the first error cancels the context the other calls see, including those started after it.
- Return only once every call that was started has returned. With no items, return nil.
