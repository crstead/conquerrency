The channel has room for one value, so the first `Request` fills the buffer and returns. The second finds the buffer full and blocks until a `Wait` receives, and if the worker is busy, or is the goroutine calling `Request`, that never happens.

A `select` with a `default` case never blocks: if none of the other cases can proceed right now, it runs `default` instead. So

```go
select {
case s.pending <- struct{}{}:
default:
}
```

is a send that happens only if there is room. Here a full buffer means a request is already pending, and that request covers this one, so doing nothing is exactly right. The buffer of 1 is what makes it work: it is the "pending" flag, and it keeps a request made before anyone waits.

Tempting fixes that fail:

- An unbuffered channel with the same `select`/`default`. A send on an unbuffered channel can proceed only when a receiver is blocked on it at that very moment, so a `Request` made while the worker is busy (or before it first calls `Wait`) silently hits `default` and is lost. Dropping values is the price of `default`, so the channel must have somewhere to keep the one value that matters.
- Sending from a new goroutine (`go func() { s.pending <- struct{}{} }()`). `Request` returns at once, but nothing collapses: three requests mean three rebuilds, and every goroutine beyond the first stays blocked until a `Wait` takes its value, which may be never: a goroutine leak.

## Rubric
1. With a buffer of 1, the second `Request` finds the buffer full and blocks until a `Wait` receives, which may never happen.
2. A `select` with a `default` case never blocks: the send happens if there is room, otherwise `default` runs; here a full buffer means a request is already pending, so dropping the new one is correct.
3. The buffer of 1 is needed: with an unbuffered channel, a non-blocking send succeeds only if a receiver is already waiting, so requests made while the worker is busy are lost.
4. Sending from a new goroutine doesn't collapse requests (each one causes a separate `Wait` to return) and leaves goroutines blocked until someone receives.
