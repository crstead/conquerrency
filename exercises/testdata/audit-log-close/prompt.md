`Log` writes audit entries in a background goroutine, so that `Add` returns **without waiting for a write** while there is room in the queue. `Close` should return **only once every added entry has been written**, so the caller can read whatever `write` wrote to straight away, without any locking.

As written, `Close` can return while entries are still waiting or being written. Fix it so that `Close` keeps its promise, and `Add` still doesn't wait for slow writes while fewer than `capacity` entries are queued.

Your workspace has `audit.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
