The waits really are random-looking: 50ms, then 5ms, then 69ms, 520ms, and so on. But every charger makes its generator with `rand.NewPCG(1, firmware)`, and they all run the same firmware, so they all have the *same* generator, drawing the same numbers in the same order. A pseudo-random generator is a deterministic function of its seed. All 300 chargers fail at 0s, all draw the same first wait, and all retry at the same instant; the 260 turned away then draw the same second wait, and so on. It prints:

```
at 0s: 300 tried, 0 accepted
at 50ms: 300 tried, 40 accepted
at 55ms: 260 tried, 0 accepted
at 124ms: 260 tried, 40 accepted
at 644ms: 220 tried, 40 accepted
at 1.027s: 180 tried, 40 accepted
at 3.387s: 140 tried, 40 accepted
at 4.988s: 100 tried, 40 accepted
at 13.968s: 60 tried, 40 accepted
at 22.248s: 20 tried, 20 accepted
all accepted after 22.268s
```

Each wave is everyone still waiting, so every wave overloads the backend: 40 are stored and the rest are turned away together (at 55ms all 260 are turned away, because the first 40 are still being stored). In between, the backend sits idle. One after another, 300 reports at 40 per 20ms would take about 160ms (eight batches of 20ms); instead the last drivers are billed after 22 seconds, and with more chargers the waits keep doubling. It's exactly the thundering herd that jitter is meant to break up, with jitter that is the same for everyone.

Jitter only spreads clients out if each client's randomness is *independent* of the others'. A test of one charger can't show this: one generator's output looks perfectly random. It shows up only when you look at many clients together, which is also when a fixed seed is easy to miss, because in the field each charger is its own device: nothing in the code is shared, the identical seeds are.

The fix is to give each charger its own randomness. The simplest is the top-level functions of `math/rand/v2`, which are randomly seeded when the program starts and safe to call from many goroutines:

```go
time.Sleep(rand.N(delay))
```

If replaying a charger's waits matters, seed each charger from something that's different for each, such as its serial number, or from a random seed that's written to the log (`rand.NewPCG(rand.Uint64(), rand.Uint64())`, logging both). Seeding from the clock (`time.Now().UnixNano()`) is a weaker choice: devices that boot or reconnect at the same moment, after a power cut for example, can get the same or nearby seeds.

## Answer
It prints waves of attempts: all 300 at 0s, 300 at 50ms (40 accepted), 260 at 55ms (none), 260 at 124ms, 220 at 644ms, 180 at 1.027s, 140 at 3.387s, 100 at 4.988s, 60 at 13.968s and 20 at 22.248s (40 accepted in each, 20 in the last), and `all accepted after 22.268s`. One after another, 300 reports at 40 per 20ms would take about 160ms.

- Every charger seeds its generator with the same constants (`rand.NewPCG(1, firmware)`), so every charger draws the same sequence of waits: the chargers that failed together retry at the same moment every time, just as if there were no jitter.
- Each wave is everyone still waiting, so it overloads the backend again; between waves the backend is idle.
- One charger's waits do look random; the problem is only that they are the same as every other charger's, so it shows up only when looking at many clients together.
- Fix: give each charger independent randomness, for example the top-level `math/rand/v2` functions (`rand.N(delay)`, randomly seeded and safe for concurrent use), or a seed that differs per charger (its serial number, or a random seed written to the log, to keep replay).

## Rubric
1. It prints the attempts in waves, all the chargers still waiting retrying at the same moment (300, 300, 260, …, 20, with 40 accepted per wave), and `all accepted after 22.268s`, where one after another would take about 160ms.
2. Every charger seeds its generator with the same values, so every charger draws the same "random" waits: jitter that is the same for every client doesn't spread them out, and the herd stays in lockstep.
3. A single charger's waits look random; the bug shows only across many clients, whose random sources must be independent.
4. Fix: independent randomness per charger, such as the randomly seeded, concurrency-safe top-level `math/rand/v2` functions, or a per-charger seed (serial number, or a random seed that's logged, if replay matters).
