On a multi-core machine it almost always prints fewer than 400000 visitors, a different number every run: a few, dozens or hundreds go missing. With `-race` the race detector reports data races between `TakeCount`'s plain read and write of `entries` and `Scan`'s `atomic.AddInt64`. (With a single CPU it may well print 400000, because the reporter is rarely interrupted between its two lines, but it's still a data race.)

There are two separate problems in `TakeCount`:

- **Mixed atomic and plain access.** Atomics only synchronise with other atomics. If one goroutine adds atomically and another reads with a plain `g.entries`, nothing orders the two, and it's a data race like any other. The memory model then promises nothing about the value read; the compiler may even keep it in a register. *Every* access to a variable that is updated atomically must be atomic, reads and resets included.
- **A gap between the read and the reset.** `n := g.entries` and `g.entries = 0` are two steps. Every scan that lands between them is added to `entries` and then wiped out by the reset, without ever having been counted. With eight turnstiles adding as fast as they can, the gap is hit again and again, and that is where the lost visitors go.

Making each line atomic on its own (`atomic.LoadInt64`, then `atomic.StoreInt64(&g.entries, 0)`) fixes the first problem but not the second. The race detector goes quiet, yet scans between the load and the store are still lost. The read and the reset have to be one indivisible step, which is what `Swap` does: it stores the new value and returns the old one atomically.

```go
type Gate struct {
	entries atomic.Int64
}

func (g *Gate) Scan()            { g.entries.Add(1) }
func (g *Gate) TakeCount() int64 { return g.entries.Swap(0) }
```

Then every scan is counted exactly once: it is either in the value a `Swap` returned, or still in `entries` for the next one.

The typed `atomic.Int64` would have prevented the first mistake. Its value can only be reached through its methods, so a plain `g.entries = 0` or `n := g.entries` doesn't compile as an integer access. With the older `atomic.AddInt64(&n, 1)` functions on a plain `int64`, nothing stops other code from reading or writing the variable directly.

## Answer
It almost always prints fewer than `400000 of 400000`, different on every run; `-race` reports data races between `TakeCount` and `Scan`.

- `TakeCount` reads and resets `entries` with plain accesses while `Scan` adds atomically: mixing atomic and plain access is a data race, because atomics only synchronise with atomics.
- The read and the reset are two steps: scans that land between them are wiped out by the reset, so visitors are lost.
- `atomic.LoadInt64` then `atomic.StoreInt64` removes the race but not the gap; scans in between are still lost. Fix: `Swap(0)`, which reads and resets in one atomic step.
- An `atomic.Int64` field only allows access through its methods, so the plain read and reset couldn't have been written.

## Rubric
1. It almost always prints fewer than 400000, different each run, and `-race` reports data races between `TakeCount` and `Scan`: the plain read and write of `entries` aren't synchronised with the atomic adds, because atomics only order other atomic accesses.
2. Separately, reading and then resetting is two steps, so scans that happen in between are wiped out by the reset; an atomic load then an atomic store still loses them.
3. Fix: read and reset in one step with `Swap(0)` (e.g. `entries.Swap(0)` on an `atomic.Int64`, whose methods are the only way in, so plain accesses can't be written by mistake).
