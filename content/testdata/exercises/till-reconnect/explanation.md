All 200 tills fail at 0s, while the hub is still restarting. They all wait exactly 100ms and try again at exactly the same moment. The hub is up by then, but it can only take 50 at a time: 50 get in and 150 are turned away. Those 150 all wait exactly 200ms, and come back together at 300ms, when the hub takes 50 and turns away 100. Then 700ms (50 more), then 1.5s (the last 50). It prints:

```
at 0s: 200 tried, 0 connected
at 100ms: 200 tried, 50 connected
at 300ms: 150 tried, 50 connected
at 700ms: 100 tried, 50 connected
at 1.5s: 50 tried, 50 connected
all connected after 1.52s
```

Between the waves the hub sits idle: it's busy for 20ms in each wave and then waits hundreds of milliseconds for the next. The tills failed at the same moment and use the same, fixed schedule of waits, so they stay in lockstep for ever: backing off spreads the attempts out over *time*, but not *between tills*. Each wave is as big as everyone still waiting, so every wave overloads the hub again; it's a thundering herd. The last tills wait 1.5s for a hub that could have taken everyone in 80ms, and with more tills the waves keep doubling apart: 2000 tills would need 40 waves.

The fix is **jitter**: make each till's wait random, so tills that failed together come back at different times. The usual form is "full jitter", a random wait between 0 and the backoff:

```go
time.Sleep(rand.N(delay)) // math/rand/v2
delay *= 2
```

Now the 150 tills turned away at 100ms come back spread over the next 200ms, a few at a time, and the hub takes nearly all of them as they arrive; the herd breaks up in the first round. `rand.N` from `math/rand/v2` is safe to call from many goroutines and is randomly seeded, so each till gets its own waits. (Real clients also cap the delay, and give up or alert at some point.)

## Answer
It prints the attempts in waves: 200 tried at 0s (none connected), 200 at 100ms (50 connected), 150 at 300ms (50), 100 at 700ms (50), 50 at 1.5s (50), and `all connected after 1.52s`.

- The tills fail at the same moment and all wait exactly the same, fixed backoff, so they retry at the same moment, every time.
- Each wave is everyone still waiting, so it always exceeds the hub's 50 slots: 50 get in, the rest are turned away together and come back together. Between waves the hub is idle, so it takes 1.5s instead of under 0.1s.
- Backoff spreads attempts over time but not between clients: clients that are in step stay in step (a thundering herd).
- Fix: add jitter, a random wait (for example `rand.N(delay)`, between 0 and the backoff), so tills that failed together retry at different times and the hub takes them as they arrive.

## Rubric
1. It prints waves of attempts at 0s, 100ms, 300ms, 700ms and 1.5s, with 200, 200, 150, 100 and 50 tills, 50 connecting in each wave after the first, and `all connected after 1.52s`.
2. Every till fails at the same moment and waits the same fixed backoff, so they all retry at the same moment; each wave exceeds the hub's 50 slots, and the hub is idle between waves.
3. Fix: add jitter, making each wait random (such as between 0 and the backoff), so the tills spread out and the hub can take them as they come.
