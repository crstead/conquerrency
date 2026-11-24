Both checks hold. In the bubble the fake clock starts when the test does; `NewSyncer` fetches at once (0 minutes), the ticker fires at 5 and 10 minutes, and `time.Sleep(12 * time.Minute)` returns after both, with no real time spent. So there are 3 fetches and the level is 97. Neither `t.Errorf` runs.

The test fails anyway, with a panic from `synctest.Test`: `deadlock: main bubble goroutine has exited but blocked goroutines remain`. The test never calls `s.Close()`, so the syncing goroutine is still in its `select`, waiting for the next tick or for `done`. Every goroutine started in a bubble belongs to it, and `synctest.Test` requires them all to have exited when the function it runs returns. Once that function has returned the fake clock stops, so a goroutine waiting for a tick can never be woken: `synctest` reports it as stuck rather than wait for ever.

In the program the same goroutine is harmless only because `main` calls `Close` (and the process ends anyway). In a test suite, a goroutine left behind by each test keeps running alongside later tests; the bubble turns that leak into a failure of the test that caused it. (Outside a bubble, the checker's goroutine-leak check would catch it too.)

The fix is to close the syncer inside the bubble, in the function passed to `synctest.Test`:

```go
synctest.Test(t, func(t *testing.T) {
	s := NewSyncer(...)
	defer s.Close() // or t.Cleanup(s.Close), on this inner t
	...
})
```

The bubble's `t.Cleanup` functions run inside the bubble before it checks for goroutines, so either works. A `defer s.Close()` in the outer test function, before `synctest.Test`, can't work: `s` is created inside the function literal, so it isn't even in scope there; and anything deferred in the outer function runs only after `synctest.Test` has returned (that is, after it has already panicked), and from outside the bubble. Creating the `Syncer` outside the bubble isn't the answer either: its goroutine and ticker would then use the real clock, and the 12-minute sleep in the bubble would be over before a single real tick.

## Answer
Both checks hold (3 fetches, level 97), but the test fails: `synctest.Test` panics with "main bubble goroutine has exited but blocked goroutines remain".

- The test never calls `s.Close()`, so the syncing goroutine is still in its `select` waiting for a tick or for `done` when the bubble's function returns.
- `synctest.Test` requires every goroutine started in the bubble to have exited when the function returns; the fake clock has stopped, so the goroutine could never be woken, and it's reported as a deadlock.
- Fix: `defer s.Close()` (or `t.Cleanup(s.Close)` on the inner `t`) inside the function passed to `synctest.Test`. A `defer` in the outer function can't reach `s`, and would run only after `synctest.Test` has returned, outside the bubble.

## Rubric
1. The checks hold (3 fetches at 0, 5 and 10 minutes, level 97), but `synctest.Test` fails the test with "blocked goroutines remain".
2. The test never closes the `Syncer`, so its goroutine is still waiting in its `select` when the bubble's function returns; every goroutine started in a bubble must have exited by then, and with the fake clock stopped it can never be woken.
3. Fix: close the syncer inside the bubble (`defer s.Close()` or the inner `t.Cleanup`); deferring in the outer test function runs too late, outside the bubble, and creating the syncer outside the bubble would put it on the real clock.
