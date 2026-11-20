`Tee` itself is right. It reads through `orDone`, so a quiet, open `in` can't keep it waiting after a cancel. Each event goes to whichever output is ready first, and the output that took it is set to nil, which turns its `select` case off until the next event. Every send also watches `ctx.Done()`.

The bug is inside `orDone`, the helper that is meant to make the receive safe. Its receive watches `ctx`, but its send, `out <- v`, doesn't.

Picture a busy trail when the readers stop and the service shuts down. `Tee` has taken an event from `orDone` and is in its inner `select`, trying to hand it to readers that no longer read. `orDone`, meanwhile, has received the *next* event from `in` and is blocked on `out <- v`, waiting for `Tee` to come back round its `range`.

The cancel arrives. `Tee` takes `ctx.Done()`, returns and closes both outputs: everything looks fine from outside. But `Tee` will never receive from `orDone`'s channel again, and `orDone`'s send doesn't watch `ctx`, so it blocks forever. That's one goroutine leaked per shutdown, and `orDone`'s output is never closed.

The general rule: once a stage can stop on cancel, the stage *before* it can no longer count on its sends being received. So every send in a pipeline needs a `select` with `<-ctx.Done()`, and that includes helpers like `orDone`:

```go
case v, ok := <-in:
	if !ok {
		return
	}
	select {
	case out <- v:
	case <-ctx.Done():
		return
	}
```

Tempting fixes that fail:

- A buffer of 1 on `orDone`'s output: it holds one more event, but on a busy trail `orDone` receives another, finds the buffer full and blocks as before.
- Checking `ctx.Err()` just before the send: the cancel can come after the check, while the send is already blocked.
- Dropping `orDone` and ranging over `in` directly: no helper to leak, but with `in` open and quiet, `Tee` never notices the cancel and the outputs are never closed.
- Sending to the store and then the monitor, one after the other: no leak, but the monitor has to wait for the store on every event, instead of each event being offered to both at once.

## Rubric
1. `orDone`'s send `out <- v` doesn't watch `ctx`: when `Tee` returns on the cancel mid-delivery, `orDone` is blocked sending the next event to a `Tee` that will never receive again, so it leaks (on a busy trail whose readers have stopped).
2. That send must be a `select` with `<-ctx.Done()`: once a downstream stage can stop on cancel, every send upstream of it has to watch `ctx` too.
3. A buffer only delays the block and a `ctx.Err()` check before the send can come too early; ranging over `in` without or-done never notices the cancel on a quiet, open trail.
