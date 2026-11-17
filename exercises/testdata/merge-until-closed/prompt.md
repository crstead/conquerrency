`Merge` combines two feeds of readings into one channel. It should pass on every value from both inputs, keep each input's values in their order, and close its output once **both** inputs are closed. While it waits for more values it should block, not burn CPU.

As written, the example test fails: some values never arrive. Fix `Merge`, keeping a single goroutine with a `select`.

Your workspace has `merge.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
