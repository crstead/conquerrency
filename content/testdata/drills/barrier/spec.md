Write a reusable `Barrier` for `n` goroutines: `New(n)` returns one (`n` is at least 1), and `Wait()` blocks until `n` goroutines have called it, then all `n` return.

- It's reusable: the same `n` goroutines call `Wait` again and again, once per round, and each round needs its own `n` arrivals. A goroutine released from one round may call `Wait` for the next round before the others have even woken up from this one; its arrival counts towards the next round, and must neither release nor strand anyone still leaving this one.
- With `n` of 1, `Wait` returns at once.
- Build it from a `sync.Mutex` with a `sync.Cond`, or from channels. Number the rounds (a generation counter), or give each round its own channel to close, so a woken waiter can tell that its own round is over even after the count has been reset for the next.
