The callers are careful: both the send and the wait for the reply `select` on `ctx.Done()`, so a caller whose deadline passes returns on time. The owner is the one that isn't protected.

When a caller gives up after its request was received, typically while the owner is in the slow journal write, it stops listening on its reply channel. That channel is unbuffered, so the owner's `r.reply <- result{...}` needs a receiver, and there will never be one.

The owner blocks forever on the reply to a caller that has gone. Because it's the only goroutine that serves requests, the whole store stops with it. Every later caller waits until its own deadline passes, or forever with no deadline. `Close` closes `quit`, but the owner never gets back to its `select` to see it, so `Close` hangs too.

One impatient checkout page takes the shop down.

The owner must never block on a caller. Give each reply channel room for its one answer:

```go
r.reply = make(chan result, 1)
```

The owner's send then always completes at once, whether or not anyone is still listening. An abandoned reply sits in the buffer and is garbage-collected with the channel. The caller still gives up on time, and the reservation it made stays made, which is what the journal says.

An equally valid fix is to carry the caller's `ctx` in the request and have the owner `select` on the reply send and `<-r.ctx.Done()`. The buffer of one is simpler, and it protects the owner even from a caller that just forgets to receive.

The same rule covers anything an owner sends to its clients: if a client can stop listening, the send must not be able to block (room in the buffer, or a `select` with a way out).

Tempting fixes that fail:

- Sending each reply from a new goroutine (`go func() { r.reply <- res }()`): the owner keeps going, but each reply to a caller that gave up leaves a goroutine blocked forever on the send. That's a leak per impatient caller, and goroutines are still running after `Close`.
- Waiting for the reply without a `select` on `ctx.Done()`: the owner is never stuck, but the caller no longer gives up when its deadline passes. It waits for the journal write.

## Rubric
1. A caller that gives up stops receiving from its unbuffered reply channel, so the owner blocks forever on the reply send; as the only goroutine serving requests, it takes the whole store (and `Close`) with it.
2. The owner must never block on a client: make each reply channel buffered with room for its one answer (or have the owner `select` on the send and the caller's `ctx.Done()`).
3. Replying from a new goroutine leaks a blocked goroutine per abandoned caller, and dropping the caller's `ctx` from the reply wait means it no longer gives up on time.
