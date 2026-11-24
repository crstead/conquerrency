The backoff is kept in the `Client`, which every checkout shares. Every retry by any award doubles it. When the blip makes the morning rush's awards fail together, each of them doubles the one shared `delay` as it starts its wait, so the first waits 1s, the next 2s, then 4s, 8s, … and from the seventh on, a full minute. Nothing about those awards' own history called for a minute's wait; they had failed once each. The `mu` makes it free of data races, but the logic is still wrong: the state is shared by things that should each have their own.

Resetting `delay` when an award succeeds makes it worse in a different way: one award's success cuts short the backoff of awards that are still failing.

Backoff state belongs to one run of failures, here one award's tries, so it should be a local variable in `Award`:

```go
delay := base
for try := 1; try <= tries; try++ {
	if try > 1 {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
		delay = min(delay*2, maxDelay)
	}
	...
```

The `Client` then needs no mutex at all. Each award waits 1s, 2s, 4s after its *own* failures, and the ten awards in the example test all finish at 1.2s.

If the aim was "back off harder when the service as a whole is struggling", that's a different mechanism with shared state on purpose, such as a circuit breaker or a retry budget, and it has to be designed for concurrent use, not a per-call backoff that happens to be shared.

Tempting fix that fails:

- Resetting the shared `delay` to `base` at the start of every `Award`. Awards that start together reset it together, and then double it for each other as they fail together, so the waits still grow with the number of awards failing at once.

## Rubric
1. The backoff `delay` is a field of the shared `Client`, so every award's retries double the same value: when many awards fail together, later ones wait far longer (up to `maxDelay`) than their own failures call for.
2. It isn't a data race (the mutex protects it); the bug is that per-call state is shared. A success resetting it also cuts short other awards' backoff.
3. Fix: keep `delay` as a local variable in `Award`, starting at `base` and doubling after each of that award's waits, up to `maxDelay`.
