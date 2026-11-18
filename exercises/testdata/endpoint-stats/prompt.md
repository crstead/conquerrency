## What it should do
`Recorder` keeps request stats per endpoint for a web server. Every request handler runs in its own goroutine and calls `Record` when it finishes, often for the same endpoint, and a dashboard calls `Snapshot` while requests are still coming in.

Every access to the map is already done with the mutex held.

## What goes wrong
The example test fails under the race detector.

## Your task
Fix `Recorder` so it does everything its comments promise, under any load and on any number of CPUs.
