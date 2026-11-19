A send on an unbuffered channel completes only when another goroutine receives at the same moment. Here every goroutine sends to acquire before it does any work, and the only receives are the releases that come after the work.

So every goroutine blocks on its acquire, no one ever reaches a release, and `wg.Wait` waits forever. An unbuffered channel is a semaphore with zero permits.

A buffered channel's send blocks only when the buffer is full, so its capacity is exactly the number of sends that can complete with no receiver.

With `make(chan struct{}, limit)`, the first `limit` goroutines fill the buffer and run `work`; the rest block on the acquire until a running call finishes and receives, which frees one slot and lets one waiting goroutine in.

The capacity is the limit, so the tempting values are wrong in different ways. `len(items)` never blocks anyone, so every call runs at once and the limit means nothing. `1` turns the semaphore into a mutex: it's safe, but only one call ever runs, however large `limit` is.

## Rubric
1. With an unbuffered channel the acquire send needs a simultaneous receiver, but the only receives are releases that happen after the work, so every goroutine blocks on its acquire and `ForEach` never returns.
2. A buffered send completes without a receiver only while the buffer has room, so a capacity of `limit` admits exactly `limit` goroutines past the acquire; each release (receive) frees one slot for a waiting goroutine.
3. The capacity must be exactly `limit`: `len(items)` lets every call run at once, and `1` serialises the calls instead of running `limit` side by side.
