Write a `Counter` that many goroutines can update at once: `Inc()` adds 1, `Add(n)` adds `n` (which may be negative), and `Value()` returns the current total.

- Keep the count in a `sync/atomic` `atomic.Int64` field and use its methods. No mutex, and not the older function forms like `atomic.AddInt64`.
- The zero value is ready to use, starting at 0; there is no constructor.
- No update is ever lost, however many goroutines call at once.
