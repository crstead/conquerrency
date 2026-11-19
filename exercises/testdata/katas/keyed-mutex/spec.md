Write a `KeyedMutex`: one lock per string key, so goroutines working on the same key take turns while those on different keys run in parallel. `New()` returns one with no keys locked; `Lock(key)` waits until no other goroutine holds `key`, then holds it; `Unlock(key)` releases it (only the holder calls it).

- Keep a map from key to a per-key entry, guarded by one `sync.Mutex`. Hold that mutex only to look up, create or delete entries, never while waiting for a key: a goroutine waiting on `"a"` must not hold up `Lock("b")` or `Unlock("a")`.
- Don't leak entries: an entry exists only while its key is held or waited for. Count, in each entry, the goroutines holding or waiting for its key, and delete the entry when the last of them unlocks. Deleting it while others still wait would let a later `Lock` create a fresh entry and hold the key at the same time as a waiter.
- `Len()` returns the number of entries in the map: 0 whenever no key is held or waited for.
