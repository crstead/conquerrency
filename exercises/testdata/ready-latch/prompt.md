A `Latch` lets any number of goroutines wait until something has happened, such as a server finishing start-up. `Open` should release every waiter, and the latch stays open afterwards.

As written, the example test never finishes. Fix `Latch` so it does everything its comments promise.

Your workspace has `latch.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
