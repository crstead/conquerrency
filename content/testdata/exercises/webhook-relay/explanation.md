A graceful shutdown has two halves: **stop intake**, then **drain** what was already accepted. The starter does only the first. `Shutdown` sets `closed` and closes the queue, which is the right way to stop intake: under the mutex, so no `Submit` is between its `closed` check and its send when the channel closes, and closing is what lets each worker's `range` end once the queue is empty. But then it returns straight away. The workers are still delivering the events they hold and the ones left in the queue, and the deploy's next step is to exit the process, which kills them mid-delivery. Every event `Submit` returned nil for is a promise, and the process breaks it.

Draining means waiting for the workers, which only return once the closed queue is empty and their last delivery is done:

```go
func (r *Relay) Shutdown() {
	r.mu.Lock()
	if !r.closed {
		r.closed = true
		close(r.queue)
	}
	r.mu.Unlock()
	r.workers.Wait() // the workers were started with r.workers.Go
}
```

Two details matter:

- **Every** call waits. A second call (a signal handler and a deferred cleanup both calling `Shutdown`, say) must not return just because the first call already closed the queue: its caller is just as likely to exit next. Closing happens once; waiting happens in each call.
- The wait is outside the mutex. Holding it while the workers drain would block every concurrent `Submit` (which should get `ErrClosed` at once) for the whole drain.

The range over the closed channel is what makes queued events get delivered: a closed channel still hands out its buffered values before the range ends. A worker that stopped on a separate "quit" signal instead would drop them.

## Rubric
1. The starter stops intake but doesn't drain: `Shutdown` returns while workers are still delivering in-flight and queued events, and the process exits right after, so accepted events are lost.
2. `Shutdown` must wait for the workers (a `WaitGroup` around them); they return only after the closed queue is empty and their last delivery has finished, so everything accepted is delivered first.
3. Close the queue once, under the mutex (so no `Submit` sends on a closed channel), but wait in every `Shutdown` call, outside the mutex, so a second call doesn't return early and `Submit` isn't blocked during the drain.
