`wait` reads the host's last start time under the lock, unlocks, waits until a gap after it, and only then records its own start, under the lock again. Between the read and the write, nothing stops other workers from reading the same `last` value. Every worker that asks about a host in that window works out the same "next free slot", waits until it, and goes: they all start together.

With five pages on one host and eight workers, the first worker reads the zero time and goes at once; the others read either the zero time (and go at once too) or the first worker's 0s (and all go at 1s). Either way all five fetches start within a second, and the shop sees a burst where it asked for a gap. It only looks right when requests to a host come one at a time, as in the example test.

This is check-then-act: the decision (my slot is `last + gap`) and the action that should make it true for everyone else (recording it) are in separate critical sections. The mutex prevents a data race, but not this. The fix is to *reserve* the slot in the same critical section that reads the previous one, and then wait outside the lock:

```go
c.mu.Lock()
at := time.Now()
if last, ok := c.last[host]; ok {
	at = later(at, last.Add(c.gap))
}
c.last[host] = at // reserved, even though it may be in the future
c.mu.Unlock()
// wait until at, or ctx.Done()
```

Each caller takes the next slot along: 0s, 1s, 2s, and so on, and a host that's been quiet for longer than the gap gets `now`. Waiting outside the lock keeps hosts independent, and lets a cancelled request return at once. A request cancelled while waiting leaves its slot reserved, so the next request to that host may wait a gap longer than it needs to; that is safe (it can only make the gap bigger), and giving slots back is rarely worth the complexity.

Tempting fix that fails:

- Holding the mutex across the wait. It does stop two requests to a host from taking the same slot, but there is one mutex for all hosts, so while one request waits for its turn at one shop, requests to every other shop queue behind it, and the crawler crawls one host at a time. (And a goroutine waiting for a `sync.Mutex` can't be cancelled.)

Another correct approach is to re-check after waiting: lock, and if `last + gap` has passed, record `now` and go; otherwise unlock, wait, and try again. It's correct, but waiters that wake together compete again, so a host's requests aren't served in order.

## Rubric
1. `wait` reads `last` and writes the new start time in separate critical sections; workers that read before anyone writes compute the same slot and start together, so a host gets a burst of requests instead of the gap (check-then-act, even though there's no data race).
2. Fix: reserve the start time in the same critical section that reads the previous one (`at = max(now, last+gap)`; store `at`), then wait until `at` outside the lock, selecting on `ctx.Done()`.
3. Holding the mutex across the wait is not a fix: the one lock serialises every host, so a wait at one shop holds up all the others, and a goroutine blocked on a mutex can't be cancelled.
