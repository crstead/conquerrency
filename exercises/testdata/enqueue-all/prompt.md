`Enqueue` should hand its caller a channel that **already holds every job**, in order, and is closed. Callers then receive as many jobs as they like, or none at all, without blocking and without leaving anything running.

As written, any call to `Enqueue` with at least one job never returns. Fix it.

Your workspace has `enqueue.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
