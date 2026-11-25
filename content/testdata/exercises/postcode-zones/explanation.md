`Zone` checks `z.table == nil` and then loads. Both the check and the assignment are plain accesses to a field that every request handler shares, and nothing orders them: a data race, which the race detector reports. It is also a check-then-act with a gap in it. All the handlers in the first burst read `nil` before the first load has finished, so each one reads the file itself.

Lazy setup that happens once is what `sync.Once` is for. `once.Do(f)` runs `f` exactly once. Every other caller blocks until `f` has returned, and `f`'s writes are then visible to all of them, so reading the result after `Do` needs no lock. `sync.OnceValue(load)` wraps the same thing with its result: it returns a function that calls `load` the first time and hands back the cached table after that. Make it once, in `New`:

```go
func New(load func() map[string]int) *Zones {
	return &Zones{table: sync.OnceValue(load)}
}

func (z *Zones) Zone(postcode string) int {
	return z.table()[area(postcode)]
}
```

A `sync.Once` field next to the `table` field, with `z.once.Do(func() { z.table = z.load() })` in `Zone`, is just as good. So is a mutex held from the check to the end of the load, with a separate `loaded` bool.

Tempting fixes that fail:

- **Double-checked locking** (check, lock, check again, load): the first check still reads `table` without the lock while another handler writes it under the lock. That's still a data race, and the memory model promises nothing about what a racy read sees.
- **`sync.OnceValue` called inside `Zone`**: each call makes a brand-new once-function, so every call reads the file. The once-function has to be made once and kept.
- **Lock around the check and load, with `nil` meaning "not loaded"**: no race, and one read at a time, but a zone file with no zones gives a nil table, and then every call reads it again. "Done" needs its own state, which is what `Once` keeps for you.

## Rubric
1. The plain `if z.table == nil { z.table = z.load() }` is a data race between handlers, and a check-then-act: every handler that checks before the first load finishes sees `nil` and reads the file too.
2. Fix: `sync.Once` (or `sync.OnceValue` made once, in `New`) runs the load exactly once, makes concurrent callers wait for it, and makes its result safely visible to them all; a mutex held across the check and the load, with a separate "loaded" flag, also works.
3. Double-checked locking still reads the field without the lock (a race); `sync.OnceValue` made inside `Zone` loads on every call; a lock with a nil check reloads an empty table every time.
