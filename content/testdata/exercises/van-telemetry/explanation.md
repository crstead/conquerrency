The schedule is worked out from the retry number: `d := min(base<<(retry-1), maxDelay)`. That reads like "double each time, up to the cap", and for the first couple of hours it is. But `time.Duration` is an `int64` of nanoseconds, and `base<<(retry-1)` is computed *before* `min` caps it. A second is about 2^30 ns, so by the 35th retry the shift has pushed the value past 2^63: it wraps round to a negative number, `min` happily picks it over `maxDelay`, `jitter` scales it to another negative number, and `time.After` with a negative duration fires at once. From then on the waits are a jumble of 5m (when the wrapped value happens to be a large positive one) and nothing at all, and from the 56th retry every bit has been shifted out, `d` is 0 for good, and the van retries in a tight loop.

The van reaches the 35th retry after about two hours without signal (511s of doubling waits, then 5 minutes each), so it never shows in a test of a short dead spot, or of the first few retries. A van parked overnight in an underground depot spins its modem flat out until the signal comes back, draining the battery, and a fleet of them coming out of the depot in the morning hits head office with a flood of uploads, which is what backoff and jitter were there to prevent.

The fix is to keep the current `d` and double it only while it's below the cap, so it never gets near overflowing:

```go
d := base
for {
	if err := send(ctx, b); err == nil {
		return nil
	}
	...
	select {
	case <-time.After(jitter(d)):
	case <-ctx.Done():
		return ctx.Err()
	}
	d = min(d*2, maxDelay)
}
```

`d*2` can't overflow, since `d` is at most 5m. (Computing it from the retry number is fine too, as long as the cap is applied before the value can overflow, for example by stopping the shift once `retry` is past the point where `base<<(retry-1)` exceeds `maxDelay`.) Libraries that back off for ever, gRPC's reconnect and `cenkalti/backoff` among them, cap or multiply the previous delay in just this way.

Tempting fix that fails:

- Limiting the shift to 62 so it stays inside 64 bits: `base<<min(retry-1, 62)`. It isn't the shift count that's the problem, it's the value: a second shifted 35 places already overflows an `int64`.

## Rubric
1. `base<<(retry-1)` overflows `time.Duration` (an `int64` of nanoseconds) after about 34 retries, a couple of hours without signal, before `min` gets to cap it; the wrapped value can be negative (or later zero), so `min` picks it and `time.After` fires at once.
2. The result is a van that retries in a tight loop after a long outage, draining its battery and flooding head office when the signal comes back, which no short test shows.
3. Fix: keep the current delay and double it with the cap applied each time (`d = min(d*2, maxDelay)`), so it never grows past `maxDelay`; limiting the shift count to under 64 isn't enough.
