`Cache` sits in front of a slow pricing service. Many request handlers call `Price` at the same time, often for the same product, and the pricing service must be called **at most once per sku**. Every access to the map is already done with the mutex held.

As written, the example test fails. Fix `Price` so it does everything its comments promise. It's fine for callers to wait while a fetch is in progress.

Your workspace has `cache.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
