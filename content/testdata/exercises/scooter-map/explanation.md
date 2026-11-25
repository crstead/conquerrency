It usually prints `positions shown: 200, off the road: 0`: the retry catches the overlapping updates, at least on today's compilers and on x86. But `go run -race` reports a data race between `Update`'s write `t.pos = p` and `Read`'s read `p := t.pos`.

**Why it's a race, even with the retry.** A data race is about ordering, not about whether the value turned out right. Two accesses to `pos` are only ordered if a *happens-before* edge connects them, and with atomics that edge comes from a load that sees a store: everything written before the store is visible after the load. `Read`'s first `seq.Load()` sees the `Add` that *finished* some earlier update, so the reads that follow are ordered after that update's write. Nothing orders them against the *next* update's write, which can happen during the read. The second `seq.Load()` notices afterwards that it happened, but noticing isn't ordering. The plain read of `pos` was still unsynchronised with the write.

**What that means.** Go's memory model gives a racy read of a value bigger than a machine word, like this two-`float64` struct, no guarantee of seeing any value that was written: it can be half old and half new. The retry was supposed to throw such a value away, but that relies on the plain reads of `pos` taking effect before the second load of `seq`, and the memory model only orders plain accesses through happens-before edges, which there aren't here. A compiler or a CPU with weaker ordering, such as ARM, may let the plain reads finish after the second `seq.Load()`, and then a torn position passes the check. This is the *seqlock* pattern. In Go it's only correct if every field is itself read and written atomically.

**The colleague's version** is race-free, because every access is atomic, but it tears for certain. `Update` stores `Lat` and then `Lon`. A `Read` that runs between the two stores loads the new `Lat` and the old `Lon`, a position the scooter never had, off the road. Each atomic is indivisible on its own. A pair of them isn't, and keeping `Lat` and `Lon` consistent is an invariant across two variables.

**The fix** is to make the position one atomic value. Keep an `atomic.Pointer[Position]`, and have every update store a pointer to a new `Position` that is never changed afterwards:

```go
type Tracker struct{ pos atomic.Pointer[Position] }

func (t *Tracker) Update(p Position) { t.pos.Store(&p) }
func (t *Tracker) Read() Position    { return *t.pos.Load() }
```

The fields are written before the `Store`, and a `Load` that returns the pointer happens after it, so every `Read` gets a whole position that was really written, with no retry loop. A `sync.Mutex` (or `RWMutex`) around `pos` is also correct.

## Answer
1. It usually prints `positions shown: 200, off the road: 0`, but `-race` reports a data race between `t.pos = p` in `Update` and `p := t.pos` in `Read`.
2. The first `seq` load only orders the read after the update it saw finish; the next update's plain write isn't ordered with the plain read, and the second load detecting it afterwards creates no happens-before. A racy read of a two-word struct isn't guaranteed to be any written value, and nothing stops the plain reads from taking effect after the second check, so a torn position can get through (e.g. on ARM or with compiler reordering).
3. Race-free, but it tears: a `Read` between `Update`'s two stores gets the new `Lat` with the old `Lon`, off the road. Two atomics don't make the pair atomic.
4. Store each position as a new immutable `Position` through an `atomic.Pointer[Position]` (or guard it with a mutex).

## Rubric
1. `-race` reports a data race on `pos` between `Update`'s write and `Read`'s read, even though the output usually looks right.
2. The retry detects an overlap after the fact but creates no happens-before edge with the next update's write, so the read is still racy: its value isn't guaranteed (it can be torn) and the check can't be relied on to catch it.
3. Two separate atomics for `Lat` and `Lon` are race-free but let a read land between the two stores, giving a new `Lat` with an old `Lon`, because atomics don't keep two variables consistent.
4. Fix: publish each position as a new, never-changed value through an `atomic.Pointer[Position]` (or use a mutex).
