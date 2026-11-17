A table is split into shards. `Scan` scans every shard at the same time and sends each matching row on one channel **as soon as it's found**. The channel is closed once every shard has been scanned, so callers can `range` over it.

With a single shard `Scan` works, but with several it crashes. Fix it so it does everything its comment promises, for any number of shards.

Your workspace has `scan.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
