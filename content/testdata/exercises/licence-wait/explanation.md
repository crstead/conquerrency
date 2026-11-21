The designer calls `get` with no licence free. The loop checks `ctx.Err()`, which is still `nil` at that moment, and calls `p.cond.Wait()`, which unlocks the mutex and parks the goroutine until someone calls `Signal` or `Broadcast`.

At 50ms the deadline passes. That closes `ctx.Done()`, but a goroutine in `cond.Wait` isn't waiting on a channel, and nothing connects the context to the condition variable. The designer stays parked.

At 1s the export puts the licence back and calls `Signal`, which wakes the designer. Back in the loop, the condition `len(p.free) == 0` is now false, so the loop ends *before* the `ctx.Err()` check, and `get` hands over the licence. The program prints `designer: got licence 1 after 1s`: the designer waited twenty times their deadline, and then was given a licence they had already given up on. (The caller of `get` would most likely ignore it and never put it back, losing the pool's only licence.)

The `ctx.Err()` check isn't a way of watching the context. It only looks at the context when the goroutine happens to be running, and the goroutine only runs when the pool wakes it. Every blocking step has to be woken by the cancel itself, and `sync.Cond` can't be, by itself.

If the export never put the licence back, nobody would ever call `Signal`, and the designer would wait forever. In this program, with every other goroutine finished, the runtime would detect it: `fatal error: all goroutines are asleep - deadlock!`. In a server, where other goroutines keep running, it would hang silently.

Two fixes:

- Keep the `Cond`, but have the cancel wake the waiter, and look at `ctx` after every wake-up before taking a licence:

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

- Or drop the `Cond` and keep the free licences in a buffered channel, `free chan *licence`, so waiting becomes a receive that can be put in a `select` with `<-ctx.Done()`.

## Answer
It prints `designer: got licence 1 after 1s`.

- The designer finds no free licence, checks `ctx.Err()` (still `nil`) and parks in `cond.Wait()`.
- The deadline at 50ms doesn't wake it: `cond.Wait` only returns on `Signal` or `Broadcast`, and the context can't send either.
- At 1s the export's `put` signals; the loop condition is now false, so the loop exits before checking `ctx` again and returns the licence to a designer whose deadline passed long ago.
- If the licence never came back, the designer would wait forever; here the runtime would report that all goroutines are asleep (a deadlock).
- Fix: wake waiters on cancel with `context.AfterFunc(ctx, ...)` calling `Broadcast` under the lock, and check `ctx.Err()` after every wake-up before taking a licence; or replace the `Cond` with a buffered channel of licences and `select` on it and `ctx.Done()`.

## Rubric
1. It prints `designer: got licence 1 after 1s`: the designer waits until the export puts the licence back, and then gets it despite their 50ms deadline.
2. `cond.Wait()` is a blocking step the context can't interrupt: it returns only on `Signal` or `Broadcast`, so checking `ctx.Err()` in the loop only runs when the pool wakes the goroutine; and after the wake-up the loop exits on the length check before looking at `ctx`.
3. If the licence never came back, the designer would wait forever; with nothing else running, the runtime reports a deadlock.
4. Fix: have the cancel wake the waiter (`context.AfterFunc` calling `Broadcast` while holding the mutex) and check `ctx.Err()` after every wake-up before taking a licence, or use a buffered channel of licences with a `select` on `ctx.Done()`.
