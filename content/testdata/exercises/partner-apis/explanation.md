Each breaker is correct on its own. The bug is in `breakerFor`, which looks the upstream up under the lock, releases it, loads the settings, and inserts a new breaker under the lock again. It's a check-then-act race on *which* breaker an upstream has. When a burst of requests arrives for an upstream nobody has used yet (the first minutes after a deploy, or a partner that's just been added), every one of them finds no breaker, every one loads the settings, and every one creates its own breaker and records its outcome in it. The map keeps whichever was inserted last.

So the failures are spread across breakers that are then thrown away. Ten failing requests against a threshold of 5 leave the stored breaker with one failure, closed: the partner is down and the gateway keeps sending it traffic. The config service, which is rate-limited, also gets one load per request instead of one per upstream. And a request arriving during the load loads again instead of waiting.

`-race` finds nothing, because every map access is locked. Unlocking around the slow load was right, since holding `g.mu` across it would make every request to every upstream wait for one partner's settings. What's missing is claiming the upstream in the same critical section as the lookup.

The fix is to insert a placeholder before unlocking, so the first request owns the load and later ones wait for it:

```go
g.mu.Lock()
e, ok := g.entries[upstream]
if !ok {
	e = &entry{ready: make(chan struct{})}
	g.entries[upstream] = e
}
g.mu.Unlock()
if ok {
	<-e.ready
	return e.b
}
e.b = &breaker{settings: g.load(upstream)}
close(e.ready)
return e.b
```

Closing `ready` after setting `e.b` is what makes it safe for the waiters to read `e.b`: a receive from a closed channel happens after the close. `State` must not wait for a load: it checks `ready` with a `select` and `default`. (`golang.org/x/sync/singleflight` does the waiting part, but you'd still need the map entry to keep the breaker.)

Tempting fixes that fail:

- Holding `g.mu` across `load`. There's one breaker per upstream, but every request to every upstream, and the status page, waits whenever any upstream's settings are loading.
- Loading without the lock, then rechecking under the lock and keeping the breaker that got there first. That fixes the split counts, but every request in the burst still loads the settings, which is what the config service's rate limit is there to prevent.

## Rubric
1. The lookup and the insert are separate critical sections, so concurrent first requests for an upstream each create their own breaker (check-then-act); the failures are split between breakers and the one kept doesn't open, though every access is locked.
2. The settings are also loaded once per request in the burst instead of once per upstream, and a request arriving during the load loads again instead of waiting.
3. Fix: claim the upstream in the same critical section as the lookup with a placeholder entry, load without the lock, then publish the breaker and close a ready channel that later requests wait on.
4. The registry lock mustn't be held during the slow load, or every upstream and `State` wait for it; and rechecking after an unlocked load still loads many times.
