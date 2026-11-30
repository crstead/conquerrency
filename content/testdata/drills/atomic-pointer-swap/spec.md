Write a `Holder` for a `Config` that many goroutines read without locks while it is replaced underneath them: `New(c)` returns one holding `c`, `Load()` returns the current config, `Store(c)` replaces it, and `Update(f)` replaces it with `f` applied to the current one.

- Keep a pointer to the current config in an `atomic.Pointer[Config]` field. No mutex. A `Config` is never changed once stored: every change stores a pointer to a new one, so a reader holding an old pointer keeps seeing the old values.
- `Load` never blocks, even while an `Update` is running. It is never nil after `New`.
- `Update` must not lose changes: read the current pointer, compute `f` of a copy, and install the result with `CompareAndSwap`; if another `Store` or `Update` got in first, start again from the new current config, calling `f` again. So `f` may be called more than once and must have no side effects other than its result.
