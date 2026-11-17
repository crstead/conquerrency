`Call` runs a function that might be slow and returns its result, or gives up with `ErrTimeout` once the deadline has passed. It must return **as soon as** either happens, and once the slow function eventually finishes, nothing `Call` started may be left behind.

As written, the example test fails, even though `Call` returns the right error at the right time. Fix it.

Your workspace has `call.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
