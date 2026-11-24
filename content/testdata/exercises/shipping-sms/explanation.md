The limiter itself is fine: it holds `perSecond` tokens, `wait` takes one, and each token comes back a second after it was taken, so one limiter lets at most `perSecond` calls through in any second.

The trouble is where it's made. Each worker calls `newLimiter` at the top of its own goroutine, so there are `workers` limiters, each with its own `perSecond` tokens. The provider counts texts from the account, whichever worker sends them, so the account gets up to `workers × perSecond` texts a second: in the example test, all 20 texts go out at 0s, four workers times five tokens.

A limit belongs to the thing that is limited. Here that's the account, so there must be exactly one limiter for the whole of `SendAll`, made before the workers start and shared by all of them:

```go
lim := newLimiter(perSecond, time.Second)
for range workers {
	wg.Go(func() {
		for m := range jobs {
			if lim.wait(ctx) != nil {
				continue
			}
			...
```

`wait` is safe to call from many goroutines at once, since all it does is receive from a channel. With the fix the 20 texts start five at a time at 0s, 1s, 2s and 3s. (If several `SendAll` calls could run at once for the same account, the limiter would have to live outside `SendAll` too, for example in a struct that owns the account.)

Tempting fix that fails:

- Giving each worker a share of the limit, `newLimiter(perSecond/workers, time.Second)`. It never goes over the limit, but integer division wastes the remainder (with 5 a second and 4 workers, each gets 1, so only 4 a second go out), and a worker that's stuck in a slow send wastes its share while the others sit idle.

## Rubric
1. Each worker makes its own limiter, so there are `workers` independent limits; the provider counts the account's texts as a whole, so up to `workers × perSecond` go out each second.
2. The fix is one limiter made once in `SendAll`, before the workers start, and shared by every worker; `wait` is safe to call concurrently.
3. Splitting the limit into a share per worker isn't the same: it loses the remainder of the division and wastes the share of a worker that is busy, so texts go out slower than the limit allows.
