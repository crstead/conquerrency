The subscriber channels are unbuffered, so each `ch <- q` in `Publish` completes only when the alert receives it, and `Publish` holds `f.mu` for that whole time.

98 and 99 are below the limit: the alert receives each and loops, and main prints `published 98` and `published 99`. When the alert receives 101, main's send completes, it unlocks and prints `published 101`. The alert, meanwhile, is in `notify`, which takes 10ms.

Main goes straight on to `Publish(102)`: it locks `f.mu` and blocks on `ch <- q`, because the alert isn't receiving. After 10ms the alert prints `notified: ACME is at 101` and calls `f.Unsubscribe(id)`, which waits for `f.mu`.

Now main holds `f.mu` and waits for the alert to receive, and the alert waits for `f.mu` before it can get back to receiving. Neither can move: the runtime aborts with `fatal error: all goroutines are asleep - deadlock!` after the four lines. Main is in `Publish`'s send, the alert in `Unsubscribe`'s `Lock`.

It's a lock-order deadlock in disguise. One side holds the mutex while waiting on the channel, and the other needs the mutex before it will serve the channel. Holding a lock across a blocking channel operation (or any call that can wait on someone else) makes that someone else's progress depend on the lock.

It happens on every run. `notify` takes 10ms, and main gets from one publish to the next locked send in far less, so by the time the alert unsubscribes, `Publish(102)` always holds the lock. Without `notify` it would be a race between the alert's `Lock` and main's next `Lock`: sometimes fine, sometimes stuck.

A buffer doesn't fix it. With a buffer of `n`, `Publish` only blocks once the buffer is full, but the alert stops receiving after it fires, and a feed that never stops fills any buffer. Then it's the same deadlock, just later.

Fixes, from the subscriber's side or the feed's:

- The alert keeps receiving while it unsubscribes: `go f.Unsubscribe(id)` and carry on ranging (ignoring the quotes) until `Unsubscribe` closes the channel. The publisher's sends keep completing, so it unlocks between quotes and `Unsubscribe` gets the lock. It works, but every subscriber has to know the rule.
- `Publish` doesn't wait while holding the lock. The obvious version, copying the channels under the lock and sending after unlocking, is a trap: `Unsubscribe` can then close a channel while `Publish` is sending on it, and a send on a closed channel panics. It needs each subscription to have its own `done` channel, which `Unsubscribe` closes instead. `Publish` then sends with `select { case ch <- q: case <-sub.done: }` after unlocking, and the alert returns once it has unsubscribed, rather than waiting for its quote channel to close.

A non-blocking send (`select` with `default`) under the lock also avoids the deadlock, but silently drops quotes for any subscriber that is busy for a moment.

## Answer
It prints `published 98`, `published 99`, `published 101` and `notified: ACME is at 101`, and then crashes with `fatal error: all goroutines are asleep - deadlock!`.

- While the alert is in `notify`, main calls `Publish(102)`, which locks `f.mu` and blocks sending on the alert's unbuffered channel. The alert then calls `Unsubscribe`, which waits for `f.mu`. Main holds the lock waiting for the alert to receive, the alert waits for the lock before it receives: a cycle.
- It happens every run, because `notify` takes long enough that `Publish(102)` always has the lock first. A buffer only postpones it: the alert stops receiving, so an endless feed fills any buffer.
- Fix: never wait on a subscriber while holding the lock, or keep the subscriber receiving. For instance, unsubscribe from a separate goroutine and keep draining until the channel closes; or have `Publish` send after unlocking, with a per-subscription `done` channel closed by `Unsubscribe` (rather than closing the quote channel, which `Publish` could then send on and panic).

## Rubric
1. It prints the three `published` lines and the notification, then deadlocks (all goroutines asleep): main is in `Publish(102)` holding `f.mu` and blocked sending to the alert, and the alert is in `Unsubscribe` blocked on `f.mu`.
2. It's a cycle caused by holding a lock across a blocking send: the publisher waits for the alert to receive while holding the mutex, and the alert needs the mutex before it will receive again.
3. It happens on every run (the 10ms `notify` lets `Publish(102)` take the lock first), and a buffer only postpones it, since the alert stops receiving and an endless feed fills any buffer.
4. A working fix breaks the cycle: the subscriber keeps receiving while it unsubscribes (e.g. `go f.Unsubscribe(id)` and drain until closed), or `Publish` never blocks while holding the lock; sending after unlocking needs care, because closing the channel in `Unsubscribe` could then make a send panic.
