The request calls `get` with no connection free. The loop checks `ctx.Err()`, which is still `nil` at that moment, and calls `p.cond.Wait()`, which unlocks the mutex and parks the goroutine until someone calls `Signal` or `Broadcast`.

At 50ms the deadline passes. That closes `ctx.Done()`, but a goroutine in `cond.Wait` isn't waiting on a channel, and nothing connects the context to the condition variable. The request stays parked.

At 1s the report puts the connection back and calls `Signal`, which wakes the request. Back in the loop, the condition `len(p.free) == 0` is now false, so the loop ends *before* the `ctx.Err()` check, and `get` hands over the connection. The program prints `request: got connection 1 after 1s`: the request waited twenty times its deadline, and then was given a connection it had already given up on. (Its caller would most likely ignore it and never put it back, losing the pool's only connection.)

The `ctx.Err()` check isn't a way of watching the context. It only looks at the context when the goroutine happens to be running, and the goroutine only runs when the pool wakes it. Every blocking step has to be woken by the cancel itself, and `sync.Cond` can't be, by itself.

If the report never put the connection back, nobody would ever call `Signal`, and the request would wait forever. In this program, with every other goroutine finished, the runtime would detect it: `fatal error: all goroutines are asleep - deadlock!`. In a server, where other goroutines keep running, it would hang silently.

Two fixes:

- Keep the `Cond`, but have the cancel wake the waiter, and look at `ctx` after every wake-up before taking a connection:

  ```go
  stop := context.AfterFunc(ctx, func() {
  	p.mu.Lock()
  	defer p.mu.Unlock()
  	p.cond.Broadcast()
  })
  defer stop()
  for {
  	if err := ctx.Err(); err != nil {
  		return nil, err
  	}
  	if len(p.free) > 0 {
  		break
  	}
  	p.cond.Wait()
  }
  ```

  `Broadcast` rather than `Signal`, since the waiter to wake is this one, not any one. Taking the lock in the callback matters: without it, the `Broadcast` could happen between the `ctx.Err()` check and `Wait`, and be missed.

- Or drop the `Cond` and keep the free connections in a buffered channel, `free chan *conn`, so waiting becomes a receive that can be put in a `select` with `<-ctx.Done()`.

## Answer
It prints `request: got connection 1 after 1s`.

- The request finds no free connection, checks `ctx.Err()` (still `nil`) and parks in `cond.Wait()`.
- The deadline at 50ms doesn't wake it: `cond.Wait` only returns on `Signal` or `Broadcast`, and the context can't send either.
- At 1s the report's `put` signals; the loop condition is now false, so the loop exits before checking `ctx` again and returns the connection to a caller whose deadline passed long ago.
- If the connection never came back, the request would wait forever; here the runtime would report that all goroutines are asleep (a deadlock).
- Fix: wake waiters on cancel with `context.AfterFunc(ctx, ...)` calling `Broadcast` under the lock, and check `ctx.Err()` after every wake-up before taking a connection; or replace the `Cond` with a buffered channel of connections and `select` on it and `ctx.Done()`.

## Rubric
1. It prints `request: got connection 1 after 1s`: the request waits until the report puts the connection back, and then gets it despite its 50ms deadline.
2. `cond.Wait()` is a blocking step the context can't interrupt: it returns only on `Signal` or `Broadcast`, so checking `ctx.Err()` in the loop only runs when the pool wakes the goroutine; and after the wake-up the loop exits on the length check before looking at `ctx`.
3. If the connection never came back, the request would wait forever; with nothing else running, the runtime reports a deadlock.
4. Fix: have the cancel wake the waiter (`context.AfterFunc` calling `Broadcast` while holding the mutex) and check `ctx.Err()` after every wake-up before taking a connection, or use a buffered channel of connections with a `select` on `ctx.Done()`.
