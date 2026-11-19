Write `Group[K, V]` with one method, `Do(key, fn)`, by hand (not with `golang.org/x/sync/singleflight`): concurrent calls for the same key share a single call of `fn`. The zero `Group` is ready to use.

- If no call for `key` is in flight, `Do` calls `fn` and returns its value and error. Calls for the same `key` that arrive while it runs don't call their own `fn`; they wait and return the same value and error.
- Calls for different keys don't wait for each other: their `fn`s run at the same time.
- Callers waiting for a call in flight block on a channel or a `sync.WaitGroup`, not a `sync.Cond` (the hidden tests run on a fake clock that can't see through `sync.Cond`).
- Nothing is cached: once a call has finished, the next `Do` for that key calls `fn` again, whether the last one succeeded or failed.
