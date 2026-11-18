A `Logger` writes log lines from one background goroutine, so the request handlers that call `Log` don't wait for slow disk writes. At shutdown the server calls `Close`, which must write out every line already accepted, while handlers that haven't finished yet may still be calling `Log`.

As written, a `Log` after `Close` crashes the program. Fix `Logger` so it does everything its comments promise, however `Log` and `Close` overlap.

Your workspace has `logger.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
