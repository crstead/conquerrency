Write a lossy `Queue` of ints on a buffered channel: `New(capacity)` returns an empty one (`capacity` is at least 1), `Put(v)` adds `v` and never blocks, and `Get()` removes and returns the oldest item, waiting while the queue is empty.

- When the queue is full, `Put` makes room by dropping the oldest item, then adds `v`, and returns `true`; otherwise it returns `false`. After `Put(1)` … `Put(5)` on a queue of capacity 3, `Get` returns 3, 4, 5.
- Build it from one channel made with `make(chan int, capacity)`. In `Put`, every channel operation is a case of a `select` with a `default`: try the send; if it can't happen right now, take one item off without blocking, and try again.
- No `sync`, and don't decide from `len` or `cap`: other goroutines may `Put` and `Get` at the same time, so the answer can change before you act on it.
- Many goroutines may call `Put` at once, with or without getters running; none of them may ever block.
