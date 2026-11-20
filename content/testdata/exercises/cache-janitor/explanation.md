The first cache gets one entry that expires after 50ms, and its janitor sweeps every 10ms. So `before sweep: 1`, and after 200ms a sweep has long since removed the entry: `after sweep: 0`.

`Close` calls `c.ticker.Stop()`. Stopping a ticker means it sends no more ticks; it does not close `ticker.C`. The janitor is in `for now := range c.ticker.C`, and a `range` over a channel only ends when the channel is closed. So after `Close` the janitor waits for a tick that never comes, blocked in a channel receive for ever.

That happens to every cache: the first one and the 100 report caches. `NumGoroutine` counts main plus 101 stuck janitors, so the last line is `goroutines: 102`. Each stuck janitor also keeps its `Cache` and map reachable, so that memory is never freed either. In the admin API, every report rendered leaves one more behind.

Since Go 1.23 a timer or ticker that nothing refers to any more is garbage collected even if it was never stopped, so `Stop` is not about freeing the ticker. But a goroutine blocked on a channel is never collected, whatever it is waiting for.

The ticker can't tell the janitor to stop; `Close` has to, through a channel of its own:

```go
func (c *Cache) janitor() {
	defer c.ticker.Stop()
	for {
		select {
		case now := <-c.ticker.C:
			// sweep
		case <-c.done:
			return
		}
	}
}

func (c *Cache) Close() { close(c.done) }
```

Closing `done` makes its receive ready at once, so the janitor returns. If `Close` must guarantee that no sweep is still running when it returns, the janitor can close a second channel on its way out, and `Close` waits for it. With the fix the last line is `goroutines: 1`.

## Answer
It prints `before sweep: 1`, `after sweep: 0` and `goroutines: 102`.

- The entry expires after 50ms and the janitor sweeps every 10ms, so it is gone after 200ms.
- `ticker.Stop` stops the ticks but doesn't close `ticker.C`, so each janitor's `range c.ticker.C` waits for ever: every closed cache leaves its goroutine (and its map) behind, 101 in all, plus main.
- Fix: give the cache a `done` channel that `Close` closes, and have the janitor `select` on `ticker.C` and `done`, returning (and stopping the ticker) when `done` is closed; the last line then prints `goroutines: 1`.

## Rubric
1. It prints `before sweep: 1`, `after sweep: 0` and `goroutines: 102`.
2. `Stop` only stops the ticker sending; it never closes `ticker.C`, so the janitor's `range` over it blocks for ever after `Close`, and every closed cache leaks its goroutine (102 is main plus 101 janitors).
3. Fix: `Close` signals the janitor through its own channel (such as closing a `done` channel), the janitor selects on that and on the ticker and returns, stopping the ticker; the last line then prints `goroutines: 1`.
