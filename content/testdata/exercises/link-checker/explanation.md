A worker pool has two channels to close, and each close has its own owner.

`out` is closed correctly: after `wg.Wait`, in its own goroutine, once every worker has returned. But a worker only returns when its `for u := range jobs` ends, and that range ends only when `jobs` is **closed** and drained. Nothing closes `jobs`.

So the feeder hands out every link and returns, the workers send every `Status`, and then each worker waits in its range for a next link or a close that never comes. `wg.Wait` never returns, `out` is never closed, and the caller's range never ends. Under `synctest` (or when nothing else is running) it's reported as a deadlock; in a long-running program the workers and the closer simply leak.

The feeder is the only sender on `jobs`, so it's the one that knows when there are no more links. It closes `jobs` after its loop:

```go
go func() {
	for _, u := range urls {
		jobs <- u
	}
	close(jobs)
}()
```

That sets off the chain: the workers' ranges end, they return, `wg.Wait` returns, and the closer closes `out` right after the last `Status`. With no links the feeder closes `jobs` at once and `out` follows.

Tempting fixes that fail:

- Closing `out` in the feeder after the last link has been handed out. Handing out a link isn't finishing it: the workers are still checking the last links, their sends then panic with "send on closed channel", and the caller's range ends without those statuses.
- `close(jobs)`, but with `wg.Wait(); close(out)` in `CheckAll` before `return`. Every worker blocks on its send on the unbuffered `out`, because the caller can't receive until `CheckAll` has returned, so `wg.Wait` never returns.
- Dropping the pool for one goroutine per link, closed with a `WaitGroup`. The channel is closed properly, but every check now runs at once, which is what the pool was there to prevent.

## Rubric
1. A worker's `range jobs` ends only when `jobs` is closed, and nothing closes it, so the workers never return, `wg.Wait` never returns and `out` is never closed: the caller's range never ends.
2. The feeder is the only sender on `jobs`, so it closes `jobs` after handing out the last link; that ends the workers' ranges and lets the closer close `out` after the last `Status`.
3. `out` must still be closed only after `wg.Wait`, in its own goroutine: closing it when the last link is handed out panics in workers still checking, and waiting before `CheckAll` returns deadlocks on the unbuffered sends.
