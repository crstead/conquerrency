When all `max` connections are in use, `Get` waits on `<-p.freed` for a `Put`, with `p.mu` still held (it is only released by the deferred `Unlock`). `Put` starts with `p.mu.Lock()`, so it waits for the lock that the waiting `Get` holds, and that `Get` is waiting for the `Put`. Neither can move, and every other `Get`, `Put` and `Stats` then queues up on the same mutex: the whole service stops the first time the pool runs out.

That is the general rule: never wait for another goroutine while holding a lock it needs. The starter breaks it a second way, by dialling with the lock held. A dial can take seconds, and for all that time every `Put`, every `Stats` and every `Get` that could have had an idle connection waits for it.

Waiting under a lock is exactly what `sync.Cond` is for. `cond.Wait` releases the mutex while it waits and takes it again before returning, and since `Put` signals under the same mutex, a wake-up can't be missed between checking and waiting. Wait in a loop, since the condition must be checked again after waking:

```go
p.mu.Lock()
for len(p.idle) == 0 && p.open >= p.max {
	p.cond.Wait()
}
```

Then either take an idle connection, or reserve a slot (`p.open++`) and unlock before dialling. Reserving under the lock matters: it is what keeps the number of dials in progress within `max`. If the dial fails, give the slot back under the lock and `Signal`, so that a waiting `Get` can dial instead. `Put` appends under the lock and signals. It never blocks.

A channel-based design works as well: a buffered channel of `max` tokens as a semaphore for open slots, and the idle connections in a buffered channel or a slice. A `Get` then selects between receiving an idle connection and taking a token to dial, with no mutex held while it waits.

Tempting fixes that fail:

- Unlocking around `<-p.freed` and locking again afterwards. `Put` can now get in, but the dial is still under the lock, so a slow dial holds everyone up. The `select` with `default` in `Put` also loses a wake-up whenever the `Put` comes between the `Get`'s unlock and its receive; the waiting `Get` then sleeps even though a connection is idle.
- Dialling without the lock but only counting the connection once the dial returns. Every `Get` that arrives during a dial sees a free slot, so a burst of requests opens far more than `max` connections.

## Rubric
1. With every connection in use, `Get` waits for a `Put` while holding `p.mu`, and `Put` needs `p.mu` first, so both wait for ever (and everything else then queues on the mutex): never wait on another goroutine while holding a lock it needs.
2. Dialling while holding the lock makes `Put`, `Stats` and `Get`s that could use an idle connection wait for a slow dial; the lock should be released for the dial.
3. Waiting must release the lock without missing a wake-up: `sync.Cond` (`Wait` in a loop that rechecks the condition, `Signal` on `Put` and on a failed dial), or channels used as a semaphore and an idle queue.
4. The slot must be reserved (`open++`) under the lock before dialling, so no more than `max` dials happen at once, and given back if the dial fails.
