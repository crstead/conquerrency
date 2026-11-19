Write a first-in, first-out `Queue` of ints that holds at most `capacity` items and is safe for concurrent use: `New(capacity)` returns an empty one (`capacity` is at least 1), `Put(v)` adds `v` at the back, waiting while the queue is full, and `Get()` removes and returns the front item, waiting while the queue is empty.

- Build it from a slice, a `sync.Mutex` and `sync.Cond` (made with `sync.NewCond`); no channels.
- Call `Wait` inside a `for` loop that rechecks the condition, never under a plain `if`.
- Putters and getters can be waiting at the same time. Every wake-up must reach a goroutine that can make progress: either keep two Conds (not full, not empty) and `Signal` the right one, or keep one Cond and `Broadcast`.
