A `Signal` tells a background worker that it has work to do again, for example rebuilding a search index after files change. A file watcher calls `Request` whenever something changes; the worker loops, calling `Wait` and then rebuilding.

## Your task
Users report that a second `Request` before the worker waits never returns. Fix `Signal` so it meets the requirements below.

## Requirements
- `Request` may be called from any number of goroutines at once, and **never blocks**.
- `Wait` blocks until a rebuild is pending, then clears it and returns.
- A `Request` made while no one is in `Wait` (the worker is busy, or hasn't started waiting yet) is kept for the next `Wait`.
- Requests that pile up before a `Wait` collapse into one: the next `Wait` returns once, and a further `Wait` blocks until a new `Request`.
- A `Request` while the worker is blocked in `Wait` wakes it.
- Nothing `Signal` starts is left running.
