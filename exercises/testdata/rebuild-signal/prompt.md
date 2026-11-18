A `Signal` tells a background worker that it has work to do again, for example rebuilding a search index after files change. A file watcher calls `Request` whenever something changes; the worker loops, calling `Wait` and then rebuilding.

Requests that pile up while the worker is busy should collapse into a single rebuild, and `Request` must never hold up the file watcher.

As written, a second `Request` before the worker waits never returns. Fix `Signal` so it does everything its comments promise.

Your workspace has `signal.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
