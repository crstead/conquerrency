On a miss, the starter still holds the read lock (its `RUnlock` is deferred to the return) when it calls `r.mu.Lock()`. A write lock is exclusive: `Lock` waits until every reader has called `RUnlock`. One of those readers is the goroutine calling `Lock`, and it can't get to its `RUnlock` until `Lock` returns. It waits for itself, on the first miss, every time.

A `sync.RWMutex` can't be upgraded from read to write. Whatever was learned under the read lock has to be given up with `RUnlock` before taking `Lock`. In between, other goroutines may change things, which is fine here, since the worst case is caching the same answer twice.

The second half of the bug is the slow call. Even after releasing the read lock first, doing the upstream lookup while holding the write lock blocks every other `Resolve` for as long as upstream takes, cached hosts included. Worse, once a writer is waiting for an `RWMutex`, new `RLock` calls wait behind it, so readers queue up behind every miss.

So hold the lock only for touching the map, and make the slow call with no lock at all:

```go
r.mu.RLock()
addr, ok := r.cache[host]
r.mu.RUnlock()
if ok {
	return addr, nil
}
addr, err := r.lookup(host) // no lock held
if err != nil {
	return "", err
}
r.mu.Lock()
r.cache[host] = addr
r.mu.Unlock()
```

Two goroutines that miss on the same host both ask upstream and both store the same answer, which the requirements allow. Asking upstream only once per host needs each in-flight lookup to be shared by the goroutines waiting for it (single-flight). That's a different pattern, and not something to get by holding a lock across the call.

Tempting fixes that fail:

- Unlocking the read lock before `Lock`, but doing the lookup under the write lock (perhaps with a second cache check). It no longer deadlocks, but every cached `Resolve` waits for the slowest upstream answer.
- Keeping the read lock and writing the map under it. Read locks are shared, so several goroutines can write the map at once: a data race, which the race detector reports and which can crash with `concurrent map writes`.

## Rubric
1. On a miss the starter calls `Lock` while still holding its own read lock, and `Lock` waits for every reader to unlock, including itself, so the first uncached `Resolve` waits for ever: an `RWMutex` can't be upgraded.
2. The read lock must be released before taking the write lock; anything learned under it may be out of date afterwards (here harmless: at worst two goroutines cache the same answer).
3. No lock may be held across the slow upstream call: doing the lookup under the write lock makes every `Resolve`, cached hosts included, wait for it, so look up with no lock and take `Lock` only to store the result.
4. Writing the map under the read lock is a data race, because many goroutines can hold the read lock at once.
