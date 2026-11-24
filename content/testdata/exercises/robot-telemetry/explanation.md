Each panel starts a goroutine that ranges over its subscription channel. Closing the panel calls `unsubscribe`, which removes the channel from the set, so `Publish` stops sending to it, but doesn't close it. `range ch` only ends when the channel is closed, so the goroutine waits for the next reading for ever. After all three panels are closed, the main goroutine and three panel goroutines are left: it prints `panels closed, goroutines: 4`. On a dashboard where operators open and close panels all day, that's a goroutine (and its panel's map) leaked every time a panel is closed.

The departing subscriber can't end the `range` itself, since it has no way to wake its own goroutine. Only the sender side can tell the receiver there's nothing more, by closing the channel. And only the sender may close it, because a send on a closed channel panics.

The comment's worry is real in general, but not here. `Publish` sends only while holding `t.mu`, and `unsubscribe` removes the channel while holding `t.mu`. Once the delete is done, no `Publish` is in the middle of sending to it (it would hold the lock), and no later `Publish` can find it. Closing it right there, under the same lock, is safe. It would be unsafe if `Publish` sent outside the lock, for example by copying the set of channels under the lock and then sending to the copy: an `unsubscribe` could then close a channel that a `Publish` is about to send to, and that `Publish` panics.

There's a second way closing goes wrong: a panel whose `Close` runs twice (from a `defer` and an error path, say) would close the channel twice, which panics too. So close only if the channel was still subscribed:

```go
return ch, func() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.subs[ch]; ok {
		delete(t.subs, ch)
		close(ch)
	}
}
```

The panel's goroutine then reads any readings still in the buffer and its `range` ends; the program prints `panels closed, goroutines: 1`.

## Answer
It prints `panels closed, goroutines: 4`: the main goroutine and the three panel goroutines, each still blocked in `range ch`.

- `unsubscribe` removes the channel so it gets no more readings, but never closes it, so the panel's `range` waits for ever: every closed panel leaks a goroutine.
- The comment is wrong here: `Publish` sends only under `t.mu`, so once `unsubscribe` has removed the channel under `t.mu`, nothing is sending to it or ever will, and it can be closed there.
- It would be unsafe if `Publish` sent without the lock (say, to a copy of the set), since a close could then come between the copy and a send, which panics.
- Fix: in `unsubscribe`, under the lock, if the channel is still in the set, delete it and close it; checking first makes a second call harmless instead of a "close of closed channel" panic.

## Rubric
1. It prints 4: the three panel goroutines are blocked for ever in `range ch`, since `unsubscribe` removes the channel but never closes it, so every closed panel leaks its goroutine.
2. Closing is safe in `unsubscribe` under the lock, because `Publish` sends only under the same lock: once the channel is removed, no send to it is in progress or will happen.
3. Closing would be unsafe if `Publish` sent outside the lock (to a copy of the set), since a send could follow the close and panic.
4. Fix: under the lock, delete and close only if the channel is still subscribed, so calling it twice doesn't close it twice.
