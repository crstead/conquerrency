`Publish` copies the subscribers under the lock and then sends to the copy without it, so that waiting out a slow partner's grace period doesn't hold up `Subscribe` and unsubscribing. That much is reasonable, but it opens a window. Unsubscribing closes a partner's channel under `h.mu`, and `Publish` no longer sends under `h.mu`. A partner that leaves while `Publish` is waiting for room in its buffer (likely, since a slow partner is often one that's on its way out) has its channel closed under the waiting `select`. A send case on a closed channel panics, and the scanning system goes down with it. The same happens to any partner that leaves between the copy and the send. The copy is a check ("these are the subscribers") that's stale by the time it's acted on.

There's a second bug: the grace periods are waited one after another. Each slow partner adds a full grace period before the partners after it in the list get the event, so two stuck partners delay everyone else by two grace periods per event, and `Publish` takes that long too.

A fix has to keep three things true at once. No close may come in the middle of a send. Unsubscribing mustn't wait for a grace period. And nobody with room waits for anybody without it.

- **Close and send under a per-subscriber lock.** Each subscriber has its own mutex, held while sending to its channel and while closing it, plus a `closed` flag. Then a close can't come in the middle of a send, and the other subscribers aren't affected by that lock.
- **A `done` channel to cut a waiting send short.** Unsubscribing first closes `done` (once), which wakes a send waiting in `select { case s.ch <- e: case <-s.done: case <-expired: }`. That send releases the subscriber's lock at once, and unsubscribing then takes it and closes the channel. It never waits out a grace period.
- **Deliver to everyone with room first, then wait for the slow ones together.** A non-blocking pass delivers to every subscriber with room straight away. Only the subscribers that were full get a goroutine each, all waiting on one shared deadline, and `Publish` waits for them all before returning, which keeps each subscriber's events in order and leaves nothing running.

Tempting fixes that fail:

- Sending under `h.mu` again, with no copy. The close can't race any more, but unsubscribing (and subscribing) waits for every grace period in progress, and the slow partners still delay the others one after another.
- Checking, under the lock, that the partner is still subscribed just before sending to it. That's another check-then-act: the partner can still leave while `Publish` is waiting in the `select` for it, and the close still panics there.

## Rubric
1. `Publish` sends to a copy of the subscribers without the lock, so a partner that unsubscribes (closing its channel under the lock) while `Publish` is waiting on it, or after the copy, makes the send panic: "send on closed channel".
2. The grace periods are waited one after another, so each slow partner delays every partner after it, and `Publish`, by a whole grace period.
3. Fix: send and close under a per-subscriber lock (with a closed flag), and have unsubscribe close a done channel first so that a send waiting for room gives up at once; unsubscribing then never waits for a grace period.
4. Deliver to every partner with room first without blocking, then wait for the full ones concurrently on one shared deadline, and return only when they're done, so events stay in order and nothing is left running; checking "still subscribed?" before sending, or going back to sending under the hub lock, fails.
