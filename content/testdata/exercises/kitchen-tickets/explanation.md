The drain and the deadline are right: the stations range over the rail, so they cook everything on it before they stop, and at the deadline `Close` cancels the cooking and still waits for the stations. The bug is in **stopping intake**. `Close` closes `rail` while a `Submit` may still send on it:

- A `Submit` that's waiting for room on a full rail is blocked in `k.rail <- t`. Closing a channel with a sender blocked on it makes that send panic ("send on closed channel"), so closing time crashes the kitchen display at the busiest moment, when the rail is full.
- Even with room on the rail, a `Submit` can read `closed == false`, unlock, and be about to send when `Close` sets `closed` and closes the rail. Checking a flag and then acting on it, with the lock released in between, doesn't make the two one step.

The rule is that a channel may be closed only once nothing can send on it any more. With many senders that come and go, `Close` has to make sure of that itself:

1. Under the mutex, set `closed`. `Submit` checks `closed` and registers itself as a sender (`senders.Add(1)`) under the same lock, so after this no new sender gets through.
2. Close a separate `quit` channel. Senders waiting for room `select` on it next to their send, so they wake up and return `ErrClosed` straight away.
3. `senders.Wait()`: every `Submit` that got past the check has now returned. Only then close `rail`; the stations drain it and stop.

A waiting `Submit` may find both its send and `quit` ready (if a station took a ticket at the same moment) and `select` may pick the send. That's fine: it returns nil, its ticket went on the rail before the rail was closed, so it is cooked. What can't happen any more is a nil `Submit` whose ticket is lost, or a panic.

Tempting fixes that fail:

- Holding the mutex across the send. `Close` can no longer close the rail under a sender, but it now waits behind a `Submit` that's waiting for room, and that `Submit` doesn't return until a station frees a place. (Under `synctest` it hangs outright: a goroutine blocked on a mutex isn't "durably blocked", so the fake clock never moves.)
- Re-checking `closed` in a polling loop with a non-blocking send. The waiting `Submit` no longer panics while it sleeps, but it notices `Close` only on its next poll, and the gap between check and send is still there.
- Recovering the panic in `Submit`. It hides the crash, but closing a channel that others may still send on is the mistake itself.

## Rubric
1. `Close` closes `rail` while `Submit`s may still send on it: a `Submit` blocked on the full rail panics with "send on closed channel", and the `closed` check and the send aren't atomic, so even a non-waiting `Submit` can hit it.
2. Stop intake so that no sender is left before the channel is closed: check `closed` and register as a sender under one lock, wake waiting senders with a separate `quit` channel they `select` on, wait for the senders to leave, and only then close `rail`.
3. A waiting `Submit` then returns at once with `ErrClosed`, or nil with its ticket on the rail before it closes, so every accepted ticket is cooked; holding the mutex across the send instead makes `Close` wait behind blocked senders.
