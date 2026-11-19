Write a `Map` from string keys to int values that many goroutines can use at once: `New()` returns an empty one, `Set(key, value)` stores a value, and `Get(key)` returns the value and `true`, or `0` and `false` if the key was never set.

- Guard a plain Go map with a `sync.Mutex` kept in the struct. No `sync.RWMutex`, `sync.Map` or channels.
- Every method that touches the map, reads included, takes the lock and releases it before returning.
- `Set` on an existing key overwrites it; a stored `0` is still present.
