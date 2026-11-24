Starting a goroutine per delivery does stop `Publish` from waiting for a terminal, but it creates three new problems.

- **Order.** Each update goes out in its own goroutine, and nothing orders goroutines: whichever the scheduler runs first sends first. The updates from one `Publish` call after another reach a terminal in any order, and for an order book an out-of-order update means a wrong price.
- **Pile-up.** A terminal that's slow, or has stopped reading, gets one more blocked goroutine for every update once its buffer is full. Nothing limits them, and nothing ever unblocks them if the terminal never reads again. Moving the waiting into goroutines didn't remove it; it hid it.
- **Send on closed channel.** When a terminal disconnects, unsubscribe closes its channel under the lock, but the goroutines that are still waiting to send to it aren't under the lock. They're blocked in `t.ch <- u`, and the close makes every one of them panic, which crashes the whole service. Only the sender may close a channel, and here the senders are scattered goroutines that unsubscribe can't wait for.

The fix is to send in `Publish` itself, under the lock, without ever blocking:

```go
for t := range f.subs {
	select {
	case t.ch <- u:
	default:
		delete(f.subs, t)
		t.closed = true
		close(t.ch)
	}
}
```

Sending in `Publish`, one update at a time, keeps the order. The non-blocking send means `Publish` never waits, and there's nothing left over to pile up. Sending under `f.mu`, the same lock unsubscribe closes under, means a channel is never closed while a send to it is in progress. A full buffer is where the cut-off policy goes: remove the terminal and close its channel, which it reads to the end before seeing it closed. The `closed` flag, set under the lock, keeps a later unsubscribe from closing it again.

Tempting fixes that fail:

- Sending with a plain `t.ch <- u` under the lock. Order is kept and there are no stray goroutines, but one terminal that stops reading blocks `Publish`, and every other terminal, and every `Subscribe` and unsubscribe waiting on the lock.
- A non-blocking send that drops the update when the buffer is full. Nothing blocks, but the slow terminal is left with a gap in its order book and no sign that anything is missing, which is exactly what cutting it off was for.

## Rubric
1. A goroutine per delivery loses the order: nothing decides which of the goroutines sends first, so a terminal can get updates out of order.
2. For a slow or stopped terminal the goroutines pile up blocked on its full buffer, without limit; and when it disconnects, closing its channel makes every blocked sender panic with "send on closed channel".
3. Fix: send in `Publish` under the lock with a non-blocking `select`, which keeps the order, never blocks, and can't race with unsubscribe's close under the same lock.
4. The full-buffer case carries out the policy: remove the terminal and close its channel, marked so that a later unsubscribe doesn't close it again.
