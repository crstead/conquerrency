Write `Counter`, a count that many goroutines can update and read at the same time.

- Guard the count with a `sync.Mutex` field in the struct; no `sync/atomic`, `RWMutex` or channels.
- `Inc` adds one; `Value` returns the current count. Both take the lock, including the read: a read that skips the lock races with a concurrent `Inc`.
- The zero `Counter` is ready to use (`var c Counter`), with no constructor. Methods have pointer receivers, so the mutex is never copied.
