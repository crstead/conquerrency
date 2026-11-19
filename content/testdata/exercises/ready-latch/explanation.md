A send on a channel is received by exactly one receiver, and on an unbuffered channel it also waits for that receiver. So `l.ready <- struct{}{}` releases one waiter (or blocks if nobody is waiting), and everyone else waits forever.

Closing a channel is a broadcast: every receive blocked on it returns at once, and every later receive returns immediately with the zero value. That is exactly a latch, so `Open` should `close(l.ready)` and `Wait` stays a plain receive.

But closing a closed channel panics, and `Open` must be safe to call more than once and concurrently. Guard the close with `sync.Once` (or a mutex and a flag): `l.once.Do(func() { close(l.ready) })`.

Tempting fixes that fail:

- A bare `close(l.ready)`: the second `Open` panics with "close of closed channel".
- An unguarded `open bool` flag: correct from a single goroutine, but concurrent `Open` calls race on the flag, and two of them can both see `false` and both close.
- A buffer of 1 with a non-blocking send: `Open` no longer blocks, but one token still only releases one waiter.

## Rubric
1. A send is received by only one receiver (and blocks on an unbuffered channel until there is one), so it can't release all waiters; closing the channel releases every current waiter and makes every later receive return immediately.
2. `Open` should close the channel, and `Wait` can stay a plain receive.
3. Closing an already-closed channel panics, so the close must happen exactly once even when `Open` is called repeatedly or concurrently: guard it with `sync.Once` or a mutex; an unsynchronised bool flag is a data race.
