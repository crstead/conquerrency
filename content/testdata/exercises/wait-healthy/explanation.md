`time.After(timeout)` makes a new timer each time it is called, and a `select` evaluates its cases afresh on every pass round the loop. So the starter starts a brand-new `timeout` on every pass.

With an `interval` shorter than `timeout`, a tick always arrives before the current timeout runs out. The tick case runs, the loop goes round, and the next pass makes another full-length timeout. The deadline moves back by an interval on every tick, and an unhealthy service is polled for ever.

What was meant is one deadline for the whole wait, measured from the call. Make the timer once, before the loop, and select on its channel:

```go
deadline := time.NewTimer(timeout)
defer deadline.Stop()
...
case <-deadline.C:
	return ErrNotReady
```

`deadline := time.After(timeout)` before the loop works just as well. `context.WithTimeout` does too, with `<-ctx.Done()` as the case.

A `time.After` per pass used to be a memory problem as well, because each timer stayed in memory until it fired. Since Go 1.23 a timer nothing refers to is garbage collected, so that's gone. The bug here is the meaning: a timeout made inside the loop is a timeout per pass (how long to wait for the next event), not for the whole loop.

Tempting fixes that fail:

- Checking `time.Since(start) >= timeout` when a tick arrives. It does give up, but only on the next tick after the deadline: with a 1s interval and a 4.5s timeout, at 5s instead of 4.5s.
- Sleeping an interval between checks and then looking at the clock: the same lateness, for the same reason. A deadline has to be something the loop can wake up for, not something it looks at between waits.

## Rubric
1. `time.After` inside the `select` makes a new timer on every pass, so each tick starts a fresh full timeout; with `interval` shorter than `timeout`, the timeout never runs out and the poll goes on for ever.
2. The deadline has to be made once, before the loop (a `time.NewTimer`, a `time.After` held in a variable, or a context with a timeout), and selected on alongside the ticker.
3. The deadline must be able to wake the loop by itself: checking the elapsed time only when a tick comes gives up up to an interval late.
