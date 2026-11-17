`ForEach` should call `work` once for every item, running **up to `limit` calls at the same time** (never more), and return once every call has finished.

As written, any call to `ForEach` with at least one item never returns. Fix it so that it returns, never has more than `limit` calls running at once, and still runs `limit` calls side by side when there is enough work.

Your workspace has `foreach.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
