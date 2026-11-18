## What it should do
`Merge` combines two feeds of readings, `a` and `b`, into one channel that the caller can `range` over.

- `Merge` returns its output channel at once.
- Every value received from `a` and from `b` is passed on, and each input's values keep their order. The two inputs may close at very different times.
- **The output is closed once both `a` and `b` are closed**, and not before. If both are closed and empty from the start, the output is simply closed.
- While it is waiting for more values, `Merge`'s goroutine is blocked rather than using CPU.

## What goes wrong
The example test fails: some values never arrive.

## Your task
Fix `Merge` so it does everything described above, keeping a single goroutine with a `select`.
