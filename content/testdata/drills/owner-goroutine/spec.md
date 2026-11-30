Write a `Store` of named counters whose map is owned by a single goroutine: `New` starts it, and every method talks to it over channels, sending a request that carries its own reply channel and waiting for the answer.

- `Add(key, delta)` adds `delta` to the counter and returns its new value; `Get(key)` returns the current value. Counters start at 0.
- The methods are called from many goroutines at once, and each `Add` is applied whole: concurrent `Add(k, 1)` calls return different values.
- `Close` stops the owner goroutine. No method is called after `Close`.
- Only the owner goroutine touches the map. No `sync` or `sync/atomic`.
