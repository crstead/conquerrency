The structure is a bounded queue of futures, and most of it is right: the feeder takes a slot from `sem` before starting each compression, queues the chunk's one-slot `done` channel on `pending` in order, and the sender gives the slot back only once the caller has received the chunk, so at most `ahead` chunks are in hand and the order is kept by `pending`.

The bug is in one expression: `case out <- <-done:`. When a `select` starts, Go first evaluates every case's channel operand and every value to be sent, in source order, and only then waits for a ready case. The value to send here is `<-done`, so the sender blocks in that receive **before** the `select` exists: while it waits for a chunk to be compressed, it isn't watching `ctx.Done()` at all. If the upload is cancelled while the next chunk's compression is still running, the channel stays open until that compression finishes. With a compression that is slow to notice `ctx`, that can be a very long time, and the uploader's range goes on waiting.

The two waits each need their own `select` with `ctx.Done()`:

```go
var c []byte
select {
case c = <-done:
case <-ctx.Done():
	return
}
select {
case out <- c:
	<-sem
case <-ctx.Done():
	return
}
```

Now cancellation closes the channel straight away, whether the sender is waiting for a compression or for the caller. Nothing is left blocked afterwards: the feeder gives up through its own `select`, never blocks on `pending` (which has as many places as there are slots), and each compression's goroutine finishes into its buffered `done` channel, even if nobody receives it.

Tempting fixes that fail:

- Waiting for the chunk in a `select` with `ctx`, then sending it with a plain `out <- c`. If the caller has stopped receiving when it cancels, that send blocks forever: the channel is never closed and the sender leaks.
- Giving each chunk's slot back as soon as it's compressed. That bounds compressions running, not chunks in hand: with a slow caller, compressed chunks pile up in memory far beyond `ahead`.

## Rubric
1. In `case out <- <-done:` the receive `<-done` is evaluated on entering the `select`, before it can see `ctx.Done()`, so while a chunk is still being compressed cancellation is ignored and the channel isn't closed until that compression finishes.
2. Fix: wait for the chunk in one `select` with `ctx.Done()`, then send it in a second `select` with `ctx.Done()`, releasing the slot only after the caller has received it.
3. Each wait must watch `ctx`: a plain send after the receive blocks forever when the caller stops receiving, and releasing the slot when a chunk is compressed rather than received breaks the limit of `ahead` chunks in hand.
