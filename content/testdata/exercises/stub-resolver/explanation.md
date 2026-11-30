`Resolve` gets the race itself right: every upstream is asked at once, failures are skipped, and the first address is returned. The trouble is what happens to the upstreams that lose.

`answers` is unbuffered, so each upstream's goroutine can deliver its answer only while `Resolve` is receiving. `Resolve` stops receiving as soon as it has an address. Returning runs `cancel()`, so the losers' lookups give up at once, but each of their goroutines then tries to send its `context canceled` answer on `answers`, and nobody will ever receive it. With three upstreams, every query leaves two goroutines blocked for ever, along with their stacks and everything they refer to. The garbage collector never frees a blocked goroutine, so the forwarder grows until it's restarted.

Cancelling isn't the same as freeing: the context tells the losers to stop working, but they still have to get out, and their last step is a send.

The fix is to give every upstream room for its answer, so no send can block:

```go
answers := make(chan answer, len(upstreams))
```

`Resolve` takes what it needs and leaves the rest in the buffer, the losers finish, and the channel and its contents are garbage once the last of them has. (An equally good fix: make the send a `select` with `case <-ctx.Done():`, since `ctx` is cancelled when `Resolve` returns.)

Tempting fixes that fail:

- A buffer of 1. It holds one loser's answer, and the next loser blocks just as before. The buffer has to fit every answer that might never be received, which is one per upstream.
- Closing `answers` when `Resolve` returns. The losers don't stop sending because the channel is closed: a send on a closed channel panics and takes the whole forwarder down.

## Rubric
1. `answers` is unbuffered, and once `Resolve` has an address it stops receiving: each losing upstream's goroutine blocks for ever on its send, two per query with three upstreams, and blocked goroutines are never freed.
2. `cancel()` stops the losers' lookups, but each still has to send its answer to finish, and that send has no receiver.
3. The fix gives every send room: a buffer of `len(upstreams)` (or a `select` on the send that also gives up on `ctx.Done()`); a buffer of 1 still leaks with more than two upstreams, and closing the channel makes the losers' sends panic.
