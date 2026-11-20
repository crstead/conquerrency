`merge` starts a forwarder per feed and a closer that closes `out` after `wg.Wait()`. Only NYSE has quotes, so the first three are `AAPL 100.00`, `MSFT 101.00` and `IBM 102.00`, in that order. Then the widget cancels and breaks out of its loop.

The NYSE forwarder has already taken `KO` from its feed and is in its `select`: nobody receives from `out` any more, and `ctx.Done()` is now closed, so it returns. That one stops.

The Tokyo forwarder is somewhere else: in `for q := range feed`, waiting to *receive* from a feed that is open and quiet. It only watches `ctx` while sending, so the cancel doesn't reach it; it will wait until Tokyo opens, or forever. Because it never calls `wg.Done()`, the closer is stuck in `wg.Wait()` too, and `out` is never closed.

So two goroutines are left behind, and `NumGoroutine` counts them with main: `goroutines: 3`.

If the widget kept ranging over `out` after cancelling instead of breaking, it would wait for a close that never comes. Here every goroutine would then be blocked, so the runtime would stop the program with `fatal error: all goroutines are asleep - deadlock!`; in a server it would simply hang.

A stage that reads a channel it doesn't own can't rely on that channel being closed. Its receive has to watch `ctx` as well: the or-done pattern.

```go
for {
	select {
	case q, ok := <-feed:
		if !ok {
			return
		}
		select {
		case out <- q:
		case <-ctx.Done():
			return
		}
	case <-ctx.Done():
		return
	}
}
```

With that, both forwarders return on the cancel, the closer closes `out` (so a widget still ranging sees the end), and the program prints `goroutines: 1`.

## Answer
It prints `AAPL 100.00`, `MSFT 101.00`, `IBM 102.00`, then `goroutines: 3`.

- The NYSE forwarder is in its send `select` when the cancel comes, so it takes `ctx.Done()` and returns.
- The Tokyo forwarder is blocked receiving in `range feed` from an open, quiet feed; it only watches `ctx` while sending, so it never sees the cancel. The closer is blocked in `wg.Wait()` behind it, so `out` is never closed. Those two and main make 3.
- A widget that kept ranging after cancelling would wait forever for the close: here, a deadlock (all goroutines asleep).
- Fix: or-done; each forwarder's receive becomes a `select` on the feed and `ctx.Done()`, as well as its send. Then `out` closes on cancel and it prints `goroutines: 1`.

## Rubric
1. It prints the three NYSE quotes `AAPL 100.00`, `MSFT 101.00`, `IBM 102.00`, then `goroutines: 3`.
2. The NYSE forwarder returns on the cancel from its send `select`, but the Tokyo forwarder is blocked receiving from an open, quiet feed, where it doesn't watch `ctx`, so it leaks, and the closer leaks in `wg.Wait()` behind it, never closing `out`.
3. A consumer that kept ranging over `out` after cancelling would block forever waiting for the close; with nothing else running, the runtime reports a deadlock.
4. Each forwarder's receive must also `select` on `ctx.Done()` (or-done), so all of them return and `out` is closed on cancel; it then prints `goroutines: 1`.
