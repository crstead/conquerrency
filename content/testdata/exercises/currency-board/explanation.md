`Run` sends each rate to every display with a plain `ch <- r`, while holding `b.mu`. A display's channel has room for one rate. Once a frozen display has one rate it hasn't read, the next send to it blocks, and it blocks for ever, because nothing will read it. `Run` stops there: it stops reading the feed, so no other display gets another rate. And since it's blocked with `b.mu` held, `Latest`, `Subscribe` and unsubscribing all wait for the lock as well, so the website's rates freeze too. Even the frozen branch can't leave: its unsubscribe needs the lock that `Run` is holding while it waits on that branch. One subscriber has stopped the whole fan-out.

A bigger buffer only puts this off: a display that has stopped reading fills any buffer eventually. The publisher must never wait on a subscriber. Every send has to be non-blocking (`select` with `default`), and something has to decide what happens to a rate that doesn't fit.

Dropping the new rate (`select { case ch <- r: default: }`) keeps everyone else moving, but it's the wrong policy for rates: the display that fell behind keeps the *oldest* rate in its buffer, and shows a stale price when it next reads. For a value where only the latest matters, the right policy is to replace what's waiting:

```go
select {
case ch <- r:
	return
default:
}
select {
case <-ch: // take out the stale rate
default:
}
select {
case ch <- r:
default:
}
```

This is safe because it runs under `b.mu`, and `Run` is the only sender. Between the steps, the display can only *take* from the channel, which makes more room, and unsubscribing, which closes the channel, has to wait for the lock, so `Run` never sends on a closed channel. Holding the lock is fine now that nothing under it can block.

## Rubric
1. `Run` sends with a blocking send while holding `b.mu`: once a display that has stopped reading has a full buffer, the send blocks for ever, so the feed isn't read, no other display gets rates, and `Latest`, `Subscribe` and unsubscribing (even the frozen display's own) wait on the lock.
2. A bigger buffer only delays it; the publisher must never block on a subscriber, so every send must be non-blocking.
3. For rates, dropping the new value leaves a stale one waiting; the fix replaces it: when the buffer is full, take out the waiting rate and put the new one in.
4. That's safe under the lock with `Run` as the only sender: the display can only make room, and unsubscribe closes the channel under the same lock, so nothing is sent on a closed channel.
