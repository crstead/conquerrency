Each level is an `atomic.Int64`, and `Move` takes the sofas with a `CompareAndSwap` loop, so no level is ever torn, none goes below zero and no move is lost. The race detector has nothing to report. The bug is in what the atomics can't cover: a move changes *two* levels, and the stock check needs them to agree. `Move` takes the sofas out of `from` in one step and adds them to `to` in another. A `Report` that runs between the two sees the sofas in neither warehouse, so the total comes up short. A `Report` that loads `to` before a move and `from` after it can also count the moved sofas twice. Each load is atomic, but the loop of loads isn't one moment.

An atomic makes one variable's update indivisible. An invariant that spans two variables, here that the levels add up to the total stock, needs every change to *both* and every read of both to be one indivisible step. Atomics can't give you that for two separate variables. Use a `sync.Mutex` held by `Move` around the check and both changes, *and* by `Report` and `Level` while they read, with the levels as plain integers under it:

```go
func (s *Stock) Move(from, to string, n int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// check both warehouses exist and from has n, then:
	s.levels[from] -= n
	s.levels[to] += n
	return nil
}

func (s *Stock) Report() map[string]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.levels)
}
```

The other correct way keeps it lock-free by making the whole state *one* atomic variable. Keep all the levels in a map behind an `atomic.Pointer` and never change a map once it's stored. `Move` copies the current map, changes the copy and installs it with `CompareAndSwap`, starting again if another move got in first. `Report` then loads one pointer, and that's one consistent moment.

Tempting fixes that fail:

- **A mutex in `Move` only**: moves no longer overlap, but `Report` doesn't take the mutex, so it still loads the levels between a move's two changes. The lock only protects an invariant if the readers hold it too.
- **One map behind an `atomic.Pointer`, but installed with a plain `Store`**: every report is consistent, but two moves that copy the same map each store their own copy, and the second throws away the first. Moves that returned nil are lost, and two moves can both take the last sofas, which the next stored map then forgets.

## Rubric
1. Every access is atomic and there's no data race, but a move changes two levels in two separate steps, so a `Report` between them (or loading the levels one by one around a move) sees sofas missing or counted twice, and the levels don't add up.
2. Atomics make one variable indivisible, not an invariant across two: the check-and-change of both levels and the reading of all of them must each be one step.
3. Fix: a mutex held by `Move` and by `Report` (and `Level`) alike, not by `Move` alone; or all the levels in one immutable map behind an `atomic.Pointer`, installed with a `CompareAndSwap` retry loop rather than a plain `Store`, which loses moves.
