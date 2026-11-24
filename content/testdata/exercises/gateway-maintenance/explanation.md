The starter models a maintenance window as a held mutex: `Maintenance` locks it, a goroutine sleeps for the window and unlocks it, and `Do` waits by locking and unlocking it. The example test hangs (until the test timeout) instead of finishing at once, and the reason is particular to `synctest`.

In a bubble the fake clock only moves when **every** goroutine in the bubble is *durably blocked*: blocked on something only another goroutine in the bubble can end, such as a channel made in the bubble, a `select` on such channels, `time.Sleep`, `sync.Cond.Wait` or `WaitGroup.Wait`. Locking a `sync.Mutex` is not on that list (nor is I/O or a system call): the runtime can't tell that only the bubble could unlock it. So with the sleeper in `time.Sleep(30m)` and `Do` blocked in `Lock`, the bubble never counts as idle, the clock never reaches 30 minutes, the sleeper never unlocks, and the test waits for ever.

The hang isn't only a testing nuisance; it points at real faults in the design:

- A goroutine blocked in `Lock` can't give up: `Do` can't honour `ctx` while it waits, so a checkout whose request is cancelled still waits out the whole window.
- A second `Maintenance` during a window blocks the webhook handler until the first window ends, and then starts its window late, from that moment, rather than ending when the gateway said.

The fix is to store the window as data and wait on the clock, never on a lock:

```go
type Client struct {
	mu    sync.Mutex
	until time.Time // guarded by mu, never held while waiting
}

func (c *Client) Maintenance(d time.Duration) {
	// under mu: until = the later of until and time.Now().Add(d)
}

func (c *Client) Do(ctx context.Context, call func(context.Context) error) error {
	for d := c.wait(); d > 0; d = c.wait() { // the window may be extended meanwhile
		t := time.NewTimer(d)
		select {
		case <-t.C:
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		}
	}
	return call(ctx)
}
```

Waiting on a timer and `ctx.Done()` in a `select` is durably blocking in a bubble (the context and timer are made in it), it can be interrupted, and the call goes through exactly when the window ends. Extending a window is just moving `until` later; a waiting `Do` finds the new end when its timer fires and waits again. `InMaintenance` compares `time.Now()` with `until`, so it answers at once and is false from the instant the window ends.

Polling with `TryLock` and a short sleep would be durably blocking too, so the test no longer hangs, but calls then go through up to a poll interval late, and overlapping windows still queue up behind each other.

## Rubric
1. The example test hangs because `synctest` advances the fake clock only when every goroutine in the bubble is durably blocked, and a goroutine waiting in `sync.Mutex.Lock` isn't; with `Do` in `Lock` and the window goroutine in `Sleep`, time never moves.
2. Holding a mutex for the window is also wrong for production: a waiting `Do` can't honour `ctx`, and a second `Maintenance` blocks and starts its window late instead of extending to the later end.
3. Fix: keep the window's end time under a mutex that's never held while waiting, and wait in a `select` on a timer and `ctx.Done()` (looping in case the window was extended); that's durably blocking, cancellable, and calls exactly at the end, while `InMaintenance` compares the time with the end.
