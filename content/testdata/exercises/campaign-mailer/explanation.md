All ten `Enqueue` calls fit in the queue (it holds 10), so the first number is always 10: `accepted 10, sent N`. But N changes from run to run, anywhere from 0 to 10; it's usually small (0 to 3).

`Shutdown` closes `quit` and waits for the workers, and each worker's loop is:

```go
select {
case <-m.quit:
	return
case to := <-m.queue:
	send(to)
}
```

Once `quit` is closed, every time a worker comes back to the `select` with emails still queued, **both** cases are ready, and `select` picks one of the ready cases at random. So each worker has an even chance of returning each time round, abandoning whatever is still in the queue. The emails a worker was already sending finish (that's what `wg.Wait` waits for), but the queued ones, which `Enqueue` accepted and returned nil for, are simply left in the channel when the process exits. A worker may even return before sending anything, if `quit` is closed before it has taken its first email: that's how N can be 0.

That's the difference between waiting for **in-flight** work and draining **accepted** work. A graceful shutdown has to do both: the queue is part of what was promised.

The fix is to make "no more emails" something the queue itself says, so a worker can't see the end until it has taken everything before it. Close the queue instead of a separate `quit`, and have the workers `range` over it:

```go
for to := range m.queue { send(to) }  // ends only once the queue is closed and empty

func (m *Mailer) Shutdown() {
	m.mu.Lock()
	if !m.closed {
		m.closed = true
		close(m.queue)  // under the mutex Enqueue sends under: no send after it
	}
	m.mu.Unlock()
	m.wg.Wait()
}
```

`Enqueue` checks `closed` and sends under the same mutex, so no send can happen after the close. With the fix it always prints `accepted 10, sent 10`.

## Answer
It prints `accepted 10, sent N`, with N varying between runs from 0 to 10, usually small.

- After `quit` is closed, a worker's `select` has two ready cases whenever emails are still queued, and `select` picks at random, so a worker can return with accepted emails still in the queue (even before sending any).
- `wg.Wait` only waits for the emails being sent at that moment; queued emails that `Enqueue` returned nil for are lost.
- Fix: close the queue itself in `Shutdown` (under the mutex `Enqueue` uses, so nothing is sent after the close) and have the workers `range` over it; a range only ends once the closed queue is empty. Then it always prints `accepted 10, sent 10`.

## Rubric
1. It prints `accepted 10, sent N`, where N varies between runs (0 to 10, usually small).
2. Once `quit` is closed, a worker's `select` sees two ready cases while emails are queued and picks at random, so workers return leaving accepted emails in the queue; `wg.Wait` covers only the emails being sent at that moment.
3. Fix: drain the queue before stopping, by closing the queue (under the mutex `Enqueue` sends under) and having the workers `range` over it, so they stop only once it's empty; it then prints `accepted 10, sent 10`.
