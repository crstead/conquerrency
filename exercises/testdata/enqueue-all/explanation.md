A send on an unbuffered channel is a rendezvous: it blocks until another goroutine is ready to receive. `Enqueue` sends before it returns the channel, so no caller can possibly be receiving yet. The first send blocks its own goroutine forever.

A buffered channel's send blocks only when the buffer is full. With `make(chan string, len(jobs))` every send completes at once, `close` marks the channel finished without discarding what's in it, and receivers drain the buffered jobs before they see the close.

The tempting alternative is to do the sends in a new goroutine and return straight away. That stops the deadlock, but if a caller stops receiving early, the goroutine is stuck on its next send for good: a goroutine leak. Sizing the buffer to the work removes the need for a goroutine at all.

## Rubric
1. An unbuffered send blocks until a receiver is ready, and `Enqueue` sends before any caller can receive, so it blocks on its first send forever.
2. A buffered send blocks only when the buffer is full; a capacity of `len(jobs)` lets every send complete with no receiver, and closing keeps the buffered values for receivers.
3. Sending from a separate goroutine avoids the deadlock but leaks that goroutine whenever a caller stops receiving early.
