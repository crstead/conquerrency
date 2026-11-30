Write a `Cache` of string values, safe for concurrent use and built for many more hits than misses: `New(load)` returns an empty one, and `Get(key)` returns the cached value for `key`, calling `load(key)` and caching its result the first time `key` is asked for.

- Guard a plain map with a `sync.RWMutex`. A hit takes only the read lock (`RLock`), so hits run in parallel; a miss takes the write lock (`Lock`) to load and store.
- `load` is called at most once per key, even when many goroutines miss on the same key at the same time: between giving up the read lock and getting the write lock another goroutine may have stored it already, so look again before loading.
- Call `load` while holding the write lock (that's what makes "at most once" easy here). Different keys are loaded and cached separately.
