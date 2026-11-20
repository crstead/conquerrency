Every blocking step in the starter seems to watch `ctx`: the feeder checks it before reading and selects on it while sending a job, and each worker selects on it while sending a result. The step that doesn't is the one that's easy to miss because it isn't written as a receive: a worker's `for t := range jobs`. While a worker waits there for its next ticket, the only thing that can wake it is a ticket or the close of `jobs`.

The feeder closes `jobs` on one of its three ways out, when the tickets run out. When `ctx` is done it simply returns, so `jobs` is never closed. Any worker that's idle at that moment, which is the usual state when the cursor is slower than redacting, waits in its range forever. It never returns, so `wg.Wait` never returns and `out` is never closed: the caller's range never ends. Under `synctest` this shows up as a deadlock; in a server, as a pool of goroutines leaked on every cancelled export.

The rule is that the sole sender on a channel closes it on every path out, so the close belongs in a `defer` at the top of the feeder:

```go
go func() {
	defer close(jobs)
	for {
		...
	}
}()
```

Now cancellation reaches the idle workers as the end of their range, a worker that's mid-send gives up through its `select`, and once the last worker returns, the closer closes `out`. (Making each worker select on `<-jobs` and `<-ctx.Done()` instead of ranging also works; then the feeder's close only matters for the normal end.)

Tempting fixes that fail:

- Closing `out` as soon as `ctx` is done, from a goroutine that selects on `ctx.Done()` and on the `WaitGroup` finishing. The caller's range now ends on time, but the idle workers are still stuck in their range, along with the goroutine waiting for them; and a worker that sends after the close panics with "send on closed channel".
- Checking `ctx.Err()` at the top of each worker's loop body. An idle worker is blocked in the range itself and never reaches the check.

## Rubric
1. An idle worker waits in `range jobs`, which ends only when `jobs` is closed, and the feeder returns on cancellation without closing it, so those workers never return, `wg.Wait` never returns and `out` is never closed.
2. The feeder, the only sender on `jobs`, must close it on every way out (`defer close(jobs)`), or each worker must select on receiving from `jobs` and `ctx.Done()`; cancellation then ends every worker and the closer closes `out`.
3. Closing `out` early on cancellation, or checking `ctx.Err()` inside the loop body, leaves the idle workers blocked in their range (and an early close can make a late send panic).
