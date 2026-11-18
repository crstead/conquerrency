## What it should do
A `Recorder` keeps request stats per endpoint for a web server: for each endpoint, a `Stats` with the number of requests, their total latency and the slowest one.

- Every request handler runs in its own goroutine and calls `Record` when it finishes, often for the same endpoint.
- A dashboard calls `Snapshot` while requests are still being recorded.
- **Every `Record` call is counted exactly once**, however many run at the same time, on any number of CPUs.
- `Snapshot` returns the stats as they were at one moment: each request recorded so far is counted in all three fields of its endpoint's `Stats`, or in none of them.
- The map `Snapshot` returns is the caller's own copy: later `Record` calls don't change it, and changing it doesn't change the `Recorder`.
- A new `Recorder`'s `Snapshot` is empty.

## What goes wrong
The example test fails under the race detector.

## Your task
Fix `Recorder` so it does everything its comments promise, under any load and on any number of CPUs.
