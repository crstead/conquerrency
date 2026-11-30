At night every printer is idle, parked in `s.cond.Wait()` inside `Next`. `Close` has two problems.

It calls `Signal`, which wakes one waiting goroutine. That printer sees `closed`, finds the queue empty and stops. The others are never woken: nothing else will call `Signal` or `Broadcast`, since no more jobs can be submitted. They wait for ever, and so does the service waiting for them. `Submit` is right to `Signal`, since one job is work for one printer. Closing is news for every printer, so it needs `Broadcast`.

It also sets `closed` without the lock. That is a data race with the reads in `Next` and `Submit`, and the race detector reports it. It also loses wake-ups, even with `Broadcast`. A printer runs `for len(s.queue) == 0 && !s.closed { s.cond.Wait() }` under the lock. Suppose it has just seen `closed == false` and is about to call `Wait`. An unlocked `Close` can set `closed` and broadcast in that moment, before the printer is on the list of waiters. The broadcast wakes nobody, the printer then waits, and nothing will ever wake it. Under the lock, `Close` can only run before the printer's check (which then sees `closed`) or once the printer is waiting (`Wait` joins the list of waiters before it releases the lock, so the broadcast reaches it).

So: change the state the waiters check only while holding the `Cond`'s lock, then wake them; `Broadcast` after `Unlock` is fine.

```go
func (s *Spooler) Close() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.cond.Broadcast()
}
```

An `atomic.Bool` for `closed` would silence the race detector but keep the lost wake-up, since the problem is the gap between checking and waiting, not the memory access itself.

Tempting fixes that fail:

- Taking the lock in `Close` but keeping `Signal`. It's race-free, but still wakes only one printer.
- `Broadcast` without the lock. Most printers stop, but it's a data race, and a printer that is about to wait can miss the wake-up and hang.

## Rubric
1. `Close` uses `Signal`, which wakes only one waiting printer; the others wait in `Next` for ever, so closing (news for every waiter) needs `Broadcast`, while one new job can stay a `Signal`.
2. `closed` is set without the lock: a data race with the reads in `Next` and `Submit`.
3. Without the lock the wake-up can be lost: a printer that has just seen `closed == false` but isn't waiting yet misses the broadcast and then waits for ever. Changing `closed` under the lock rules this out, since a waiter checks and starts waiting without releasing it.
