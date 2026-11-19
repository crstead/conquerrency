`Merge` combines two feeds of readings, `a` and `b`, into one channel that the caller can `range` over.

## Your task
Users report that some readings never arrive. Fix `Merge` so it meets the requirements below, keeping a single goroutine with a `select`.

## Requirements
- `Merge` returns its output channel at once.
- Every value received from `a` and from `b` is passed on, and each input's values keep their order. The two inputs may close at very different times.
- **The output is closed once both `a` and `b` are closed**, and not before. If both are closed and empty from the start, the output is simply closed.
- While it is waiting for more values, `Merge`'s goroutine is blocked rather than using CPU.
