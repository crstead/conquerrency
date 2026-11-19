`c.n++` looks like one step but is three: load `n`, add 1, store the result. Two goroutines can both load 41 and both store 42, and one view is lost. Run without `-race` on a multi-core machine, the example's 8000 views often come out short, sometimes by thousands.

Even when the total happens to be right, the program has a data race: two goroutines access `n`, at least one of them writes, and nothing orders the accesses. The race detector reports it whether or not an update was actually lost.

Either fix works:

- `atomic.Int64`, with `c.n.Add(1)` in `Inc` and `c.n.Load()` in `Value`. The add is one indivisible read-modify-write, so no update is lost.
- A `sync.Mutex` locked around `c.n++` in `Inc` and around the read in `Value`.

The read needs the same protection as the write. A plain read of `n` while other goroutines write it is a data race too, even though reading an `int64` "can't do any harm": the race detector reports it, and without synchronisation Go doesn't guarantee when, or whether, the reader sees the writes. So these tempting fixes fail:

- Locking in `Inc` but returning `c.n` from `Value` without the lock.
- `atomic.AddInt64(&c.n, 1)` in `Inc` but a plain `return c.n` in `Value`. Mixing atomic and plain accesses to the same variable is a race.

The zero values of `atomic.Int64` and `sync.Mutex` are ready to use, so a zero `Counter` still works and no constructor is needed.

## Rubric
1. `c.n++` is a separate load, add and store, so concurrent increments can overwrite each other and lose views; it's a data race whether or not a view happens to be lost.
2. Make the increment indivisible: `atomic.Int64` with `Add(1)`, or a `sync.Mutex` held around `c.n++`.
3. `Value` must use the same synchronisation (`Load()` or the lock): a plain read while other goroutines write is also a data race, including a plain read of a variable that is written atomically.
