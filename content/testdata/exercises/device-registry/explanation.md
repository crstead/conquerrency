`Close` stops the owner goroutine correctly, but the callers aren't told. `call` does a plain `r.reqs <- req` on an unbuffered channel, which can complete only when the owner receives it. After the owner has returned, nothing ever will. Every handler that calls `CheckIn` or `Lookup` after that blocks forever, and so does whatever waits for the handlers, here the hub's shutdown.

The stopped owner has to be visible to the callers, and they have to wait for it in the same `select` as their send:

```go
select {
case r.reqs <- req:
case <-r.quit:
	return response{err: ErrClosed}
}
return <-req.reply
```

A receive from a closed channel is always ready, so once `Close` has closed `quit`, a caller that can't hand its request over gets `ErrClosed` at once. Selecting on `done` works just as well.

The plain wait for the reply is then safe, because `reqs` is unbuffered. A send that completes means the owner has the request in hand, and the owner always replies, on a reply channel with room for the answer.

While `Close` is running, both cases may be ready, and `select` picks either. Either outcome is fine: the request is served normally, or the caller gets `ErrClosed`.

Tempting fixes that fail:

- A `closed` flag set by `Close` and checked in `call`: the flag is read and written by different goroutines without synchronisation, a data race. And a caller that checks it just before `Close` sets it still goes on to the plain send and blocks forever.
- Closing `reqs` in `Close` (and ranging over it in the owner): the owner stops, but a caller that sends after that panics with `send on closed channel`. Closing a channel signals receivers; it can't be used to stop senders.
- Buffering `reqs`: after `Close`, a send can succeed into the buffer, and the caller then waits for a reply that nobody will ever send. A successful send must mean the owner received it.

## Rubric
1. After `Close`, the owner goroutine has returned, so a caller's plain send on the unbuffered `reqs` has no receiver and blocks forever.
2. Each send must be a `select` with `<-r.quit` (or `<-r.done`), returning `ErrClosed`; then waiting for the reply is safe, since an unbuffered send that completes was received by the owner, which always replies.
3. A shared `closed` flag is a data race and still lets a caller block; closing `reqs` makes late senders panic; a buffered `reqs` lets a request be accepted that no one will answer.
