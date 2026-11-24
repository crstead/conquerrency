The batching loop itself is right: on close it posts what's left. But that happens in the meter's goroutine, and `Close` doesn't wait for it. `close(m.in)` returns at once, the server exits, and the loop is killed with the process, wherever it had got to: perhaps still receiving the last usages from the buffer, perhaps in the middle of the last post. The more recent the usage, the more likely it's lost, hence the calls just before each deploy.

A batcher that runs in its own goroutine owns the tail, so "flush on close" is only half of not losing it. The other half is that whoever closes it has to wait until the flush has finished. The loop signals that it's done, and `Close` waits for it:

```go
func (m *Meter) Close() {
	close(m.in)
	<-m.done
}

func (m *Meter) loop(...) {
	defer close(m.done)
	...
}
```

Closing `in` is still the right way to stop the loop, because a channel close is ordered after every send that completed before it. The loop receives every usage still in the buffer and only then sees `ok == false`, so nothing queued is skipped. `Close` then returns exactly when the last post has finished (and at once if there was nothing to post). A `sync.WaitGroup` would do as well as the `done` channel.

Tempting fixes that fail:

- Sleeping in `Close` (say for `maxWait`) to "give it time". It's always too long when there's nothing to post, and too short whenever a post is slower than the sleep, so usage is still lost on a slow day at the billing provider.
- Stopping the loop with a separate `quit` channel and waiting for it to finish. The loop's `select` then has two ready cases, the queued usages and `quit`, and picks between them at random, so it can quit with usages still in the buffer, which are then never posted.

## Rubric
1. `Close` only closes the channel and returns: the last batch is posted by the meter's goroutine afterwards (if the process is still running), so usage recorded just before shutdown is lost.
2. Fix: `Close` waits for the loop to finish, e.g. the loop closes a `done` channel on return (or a WaitGroup) and `Close` waits on it after closing `in`.
3. Closing `in` (rather than a separate quit signal) is what makes the loop receive every queued usage before it stops; a sleep or a separate quit channel can still lose usage.
