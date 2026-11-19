Write a `Guard` that lets only one function run at a time and turns the others away instead of making them wait: `TryRun(f)` calls `f` and returns `true`, unless another `TryRun` on the same `Guard` is still running, in which case it returns `false` at once without calling `f`.

- Keep a "running" flag in an `atomic.Bool` field and claim it with `CompareAndSwap(false, true)`: checking and setting in one step. No mutex (not even `TryLock`), and not a separate `Load` then `Store`.
- Clear the flag when `f` returns, even if `f` panics, so the next `TryRun` can run.
- The zero value is ready to use.
