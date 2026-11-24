`Rates` keeps a map of calls so that a lookup arriving while a fetch for its pair is in flight can wait for that fetch instead of starting another. But nothing ever takes a call out of the map. The first fetch for each pair stays there for ever, so every later lookup finds it, waits on a `done` that is already closed, and gets that first result back. During the outage the first fetch of EUR/USD failed, and its error is what every EUR/USD quote has returned since. Pairs whose first fetch succeeded are no better: their rate has been frozen since the service started.

A single-flight group shares a call only while it's in flight. When the call finishes, it has to come out of the map before anyone else can find it:

```go
c.rate, c.err = r.fetch(pair)

r.mu.Lock()
delete(r.calls, pair)
r.mu.Unlock()
close(c.done)
```

Callers that were already waiting hold `c` itself, so they still get its result when `done` is closed. The next `Rate` for the pair finds nothing in the map and calls `fetch` again. That's what makes the shared error harmless: it reaches the callers who asked during the failed fetch, and no one else.

The delete must happen under the mutex, like every other access to the map: `Rate` for other pairs reads and writes it at the same time. And it's done before closing `done`, so that a caller woken by the close and asking again straight away can't find the finished call. (The other order isn't a disaster, though: such a caller would just get the result that's just come in.)

Tempting fixes that fail:

- Deleting only failed calls. The outage is forgotten, but a rate fetched successfully is then kept for ever, and quotes are priced at the morning's rate all day. If results should be cached, that's a cache with an expiry, a different thing from sharing a call in flight.
- Deleting without the lock. It's a data race on the map with every other pair's lookups, which the race detector reports, and a concurrent map write can crash the program.

## Rubric
1. Finished calls are never removed from `calls`, so the first fetch for each pair answers every later lookup: the outage's error is returned for ever (and successful rates never change).
2. The fix removes the call from the map when `fetch` returns (before closing `done`), so only callers who asked while it was in flight share its result, error included, and the next lookup fetches again.
3. The delete happens under the mutex, since lookups for other pairs use the map at the same time; deleting only on error would leave successful rates frozen.
