Write a worker pool with a graceful `Shutdown`. `Start(workers, handle)` starts `workers` goroutines (at least 1) and returns a `*Pool`; each job is handled by one of them with `handle(ctx, job)`, where `ctx` is the pool's own job context.

- `Submit(job)` hands the job to an idle worker, blocking until one takes it, and returns nil. Once `Shutdown` has been called it returns `ErrClosed`, including a `Submit` that is blocked when `Shutdown` is called, which returns at once (nil if a worker took its job after all, else `ErrClosed`).
- `Shutdown(ctx)` stops intake, lets the jobs in progress finish (their context is not cancelled while `ctx` isn't done) and returns nil once they have.
- If `ctx` is done first, `Shutdown` cancels the jobs' context, waits for every worker to return, and returns `ctx.Err()`.
- When `Shutdown` returns, no worker is running. It is called once.
- Never close a channel that `Submit` sends on.
