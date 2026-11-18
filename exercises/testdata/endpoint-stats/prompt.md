`Recorder` keeps request stats per endpoint for a web server. Every request handler runs in its own goroutine and calls `Record` when it finishes, often for the same endpoint, and a dashboard calls `Snapshot` while requests are still coming in. Every access to the map is already done with the mutex held.

As written, the example test fails under the race detector. Fix `Recorder` so it does everything its comments promise, under any load and on any number of CPUs.

Your workspace has `stats.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
