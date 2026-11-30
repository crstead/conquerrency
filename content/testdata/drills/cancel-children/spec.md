Write `Start(parent, n, worker)`: it starts `n` workers, each in its own goroutine, calling `worker(ctx, 0)` … `worker(ctx, n-1)` with one context `ctx` derived from `parent`, and returns at once with a `stop` function. Workers run until their `ctx` is done.

- Derive `ctx` with `context.WithCancel(parent)`. Cancelling `parent` then stops every worker by itself, without `stop`; and `ctx` carries `parent`'s values.
- `stop()` cancels `ctx` and returns only once every worker has returned. It doesn't cancel `parent`, and calling it more than once is fine.
- Track the workers with a `sync.WaitGroup`. `n` may be 0.
