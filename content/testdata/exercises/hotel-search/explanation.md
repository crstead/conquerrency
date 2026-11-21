The cancel fires at 50ms, long before the fastest supplier (200ms) answers. `search`'s `select` takes the `ctx.Done()` case and returns no hits and `context.Canceled`: `search: 0 results, context canceled`.

`search` stops waiting, but the queries it started don't hear about it. In `queryAll` each goroutine makes `ctx, cancel := context.WithTimeout(context.Background(), time.Second)`. The new `ctx` shadows the caller's, and because it is made from `Background` it has no parent: the user's cancel can't reach it. Its only way to be done is its own one-second timeout. So at 100ms all three queries are still inside `time.Sleep`: `queries still running 50ms later: 3`.

Each query wakes at 200, 300 and 400ms, finds its own context still live (well within a second), and produces hits, which go into the buffered `hits` channel that nobody reads: `queries that answered: 3`. Nothing is left blocked, thanks to the buffer, but every cancelled search still costs the full work at every supplier. With a new search each time the user changes the dates, most of the work done on the site's behalf is thrown away.

Deriving from the caller's context, `context.WithTimeout(ctx, time.Second)`, fixes only half of it. The derived context is now done at 50ms, but `query`'s blocking step is `time.Sleep`, which doesn't look at any context; the check `ctx.Err()` runs only after the sleep. So the program prints `queries still running 50ms later: 3`, and then `queries that answered: 0`, because each query finds its context cancelled after the sleep and returns an error instead of hits. The work still happens; only its result is discarded.

To stop the work itself, the lookup has to wait on `ctx.Done()` as well:

```go
select {
case <-time.After(s.latency):
case <-ctx.Done():
	return nil, ctx.Err()
}
```

With both changes, all three queries return at 50ms, and the program prints `search: 0 results, context canceled`, `queries still running 50ms later: 0` and `queries that answered: 0`.

## Answer
It prints `search: 0 results, context canceled`, then `queries still running 50ms later: 3`, then `queries that answered: 3`.

- `search` returns at 50ms on the cancel, with no hits.
- Each query runs under a context made from `context.Background()`, so the user's cancel never reaches it; all three are still sleeping at 100ms, then finish and send their hits into the buffer, unread.
- Deriving from `ctx` in `queryAll` alone: the context is cancelled at 50ms, but `query` sleeps without watching it and only checks `ctx.Err()` afterwards, so it prints `3` running and `0` answered.
- Also making `query` `select` on its timer and `ctx.Done()` stops the work at the cancel: `0` running, `0` answered.

## Rubric
1. It prints `search: 0 results, context canceled`, `queries still running 50ms later: 3` and `queries that answered: 3`.
2. `queryAll` gives each query a context made from `context.Background()`, which shadows the caller's `ctx` and has no parent, so the user's cancel never reaches the queries: they run to the end and their hits go unread into the buffer.
3. Deriving from `ctx` alone still prints `3` still running, because `query` blocks in `time.Sleep` and only checks `ctx.Err()` after it, but `0` answered, because each query then finds its context cancelled.
4. The lookup must also wait on `ctx.Done()` (a `select` with the timer); with both changes it prints `0` and `0`.
