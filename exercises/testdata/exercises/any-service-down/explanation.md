It prints:

```
db true
cache false
queue false
search true
any down: true
```

and it does so on every run. The output is right, but `checkAll` has a data race.

The goroutines share two variables.

`up` is safe. Each goroutine writes only its own element, `up[i]`, and different slice elements are different memory locations, so no two goroutines touch the same memory. The goroutine then reads back the element it just wrote, which is ordinary sequential code.

`main` reads the elements only after `wg.Wait` returns, and each goroutine's `Done` happens before that return, so every write is visible.

`anyDown` is not safe. Both `cache` and `queue` are down, so two goroutines write `anyDown = true`, and nothing orders those two writes: neither goroutine waits for the other.

Two accesses to the same variable from different goroutines, at least one a write, with no happens-before order between them, is a data race. It doesn't matter that both write the same value, or that `main` reads the variable only after `wg.Wait`.

Built with `-race`, the program prints the same output, then a `WARNING: DATA RACE` report showing two writes from `checkAll.func1`, and exits with status 66. A test that calls `checkAll` with these services fails under `go test -race`, even though no wrong result can be seen.

Why treat a race with a correct result as a bug? Go's memory model only describes the behaviour of programs without data races; it explicitly allows an implementation to report a race and stop the program, which is what the race detector does.

And the correctness here hangs on a coincidence: every writer stores the same constant. Change it to count the services that are down (`downCount++`) and the same unsynchronised pattern can lose updates.

The simplest fix removes the shared write altogether: drop `anyDown` and the `if !up[i]` block, and after `wg.Wait()` end with `return up, slices.Contains(up, false)`. The output is unchanged and the race detector is silent. An `atomic.Bool` (`anyDown.Store(true)`) or a mutex around the write also works.

## Answer
It prints `db true`, `cache false`, `queue false`, `search true`, `any down: true`, every time, but it has a data race.

- The `up` slice is fine: each goroutine writes a different element (a different memory location), and `main` reads them after `wg.Wait`, which happens after every goroutine's `Done`.
- `anyDown` is written by two goroutines (for `cache` and `queue`) with nothing ordering the writes, which is a data race even though both write `true` and the result is right; the race detector reports it, so a test of `checkAll` fails under `-race`.
- Simplest fix: don't write `anyDown` in the goroutines; after `wg.Wait()` compute it from `up`, e.g. `slices.Contains(up, false)`. An `atomic.Bool` or a mutex also works.

## Rubric
1. It prints each service with its result in order (`db true`, `cache false`, `queue false`, `search true`) and then `any down: true`, on every run.
2. Writing `up[i]` is safe: each goroutine writes a different element, so they never touch the same memory, and `wg.Wait` orders all the writes before `main` reads them.
3. The two writes of `anyDown = true` (from the `cache` and `queue` goroutines) aren't ordered by any synchronisation, so they are a data race that the race detector reports, even though both write the same value and the output is right.
4. Fix it by computing `anyDown` from `up` after `wg.Wait` (e.g. `slices.Contains(up, false)`), or by making the write synchronised with an `atomic.Bool` or a mutex.
