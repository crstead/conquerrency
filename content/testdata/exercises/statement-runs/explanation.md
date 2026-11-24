The starter stops intake correctly (`closed` is set under the same mutex `Start` checks before it adds to the `WaitGroup`) and drains correctly as long as every render finishes. What it never does is look at `ctx`. `running.Wait()` can't be interrupted, so one render that hangs on the storage service keeps `Shutdown` waiting for ever. The orchestrator's grace period then runs out and the pod is killed, which is exactly the abrupt stop the graceful shutdown was meant to avoid: renders cut off mid-write, with nothing cleaned up.

A graceful shutdown needs a **deadline**, and the deadline has two parts: stop waiting, and make the stragglers stop too. Waiting is made interruptible by moving `Wait` into a goroutine that closes a channel, and selecting on that and `ctx.Done()`:

```go
finished := make(chan struct{})
go func() {
	r.running.Wait()
	close(finished)
}()
select {
case <-finished:
	r.cancel()
	return nil
case <-ctx.Done():
	r.cancel()  // tell the stragglers to stop
	<-finished  // and wait until they have
	return ctx.Err()
}
```

At the deadline, `Shutdown` cancels the job context and then still waits for the renders to return. A render that's told to stop usually needs a moment to clean up (abort the upload, release a lock); returning before that leaves it running while the process exits, which is the original problem again. Because the renders respect their context, that last wait is short.

Tempting fixes that fail:

- Returning `ctx.Err()` at the deadline without cancelling and waiting. `Shutdown` now returns on time, but the hung render is still running (and, never cancelled, never stops), so the process exits under it.
- Cancelling the job context as soon as `Shutdown` is called. Nothing hangs any more, but renders that would have finished within the grace period are cut off: that's an abrupt stop, not a drain.

## Rubric
1. The starter never looks at `ctx`: `running.Wait()` can't be interrupted, so a hung render keeps `Shutdown` waiting past the grace period until the pod is killed.
2. Make the wait interruptible: wait for the `WaitGroup` in a goroutine that closes a channel, and `select` on that channel and `ctx.Done()`; while `ctx` isn't done, the renders are left to finish uncancelled.
3. At the deadline, cancel the renders' context and still wait for them to return before returning `ctx.Err()`; returning without the cancel, or without the wait, leaves renders running as the process exits, and cancelling at once isn't a drain.
