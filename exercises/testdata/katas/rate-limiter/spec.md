Write a rate limiter: `New(n, per)` returns a `*Limiter` whose `Wait(ctx)` lets at most `n` calls through in any span of time `per` long (`n` is at least 1, `per` is positive).

- `Wait` returns nil as soon as letting the call through keeps to the limit, and blocks until then otherwise: with `New(3, time.Second)`, ten calls return at 0s, 0s, 0s, 1s, 1s, 1s, 2s, 2s, 2s and 3s.
- The window slides: it isn't reset on the second. If one call goes through at 0s and two at 0.5s, the next can go through at 1s and the one after at 1.5s.
- If `ctx` is done before the call can go through, `Wait` returns `ctx.Err()` at once, and the call doesn't count towards the limit.
- `Wait` is called from many goroutines at once.
