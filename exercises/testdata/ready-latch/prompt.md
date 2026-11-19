A `Latch` lets any number of goroutines wait until something has happened, such as a server finishing start-up. A new `Latch` starts shut.

## Your task
The example test never finishes. Fix `Latch` so it meets the requirements below.

## Requirements
- `Wait` blocks until the latch is open; it never returns before `Open` has been called.
- **`Open` releases every goroutine blocked in `Wait`, however many there are.**
- Once open, the latch stays open: any later `Wait` returns at once.
- `Open` never blocks, even with nobody waiting.
- `Open` may be called more than once, including from several goroutines at the same time as each other and as `Wait`.
