`Counter` counts page views for a web server. Every request handler runs in its own goroutine and calls `Inc`, and a dashboard calls `Value` while requests are still coming in. No view may ever be lost.

As written, the example test fails under the race detector. Fix `Counter` so it does everything its comments promise. A zero `Counter` must be ready to use.

Your workspace has `counter.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
