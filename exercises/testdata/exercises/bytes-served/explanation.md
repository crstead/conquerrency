It prints a total well short of 1,000,000,000, and a different one on every run. When this exercise was verified, runs on a multi-core machine printed totals such as `served 280344000 bytes` and `served 294160000 bytes`.

The four goroutines all add to the same variable, `total`, with no synchronisation.

`total += size` looks like one step but is three: load `total`, add `size`, store the result. Two goroutines can both load the same value, both add 1,000, and both store; one of the two additions is lost.

The goroutines run this in a tight loop on separate cores, so their loads and stores interleave all the time and most additions are overwritten. How many are lost depends on the timing, which is why the total changes from run to run.

On a single core (`GOMAXPROCS=1`) it printed the right total on every run when this was verified: each goroutine finishes its loop before the scheduler switches to the next one. That doesn't make the code correct; it only hides the bug.

The program has a data race whether or not an update is lost: several goroutines write `total` and nothing orders those writes. With `-race`, `/run` prints `WARNING: DATA RACE` reports and exits with status 66, even on a run that happens to print the right total.

The simplest fix keeps the shared write out of the loop: each goroutine adds up its own log in a local variable, then adds that sum to the total once, with the total made safe for concurrent use. `atomic.Int64` with `total.Add(sum)` does that, as does a `sync.Mutex` held around `total += sum`.

Using `atomic.Int64` and `total.Add(size)` inside the loop also gives the right answer. It is just slower, because the four cores fight over one variable on every response.

Either way it prints `served 1000000000 bytes` on every run, and the race detector is silent.

## Answer
It prints a total well short of `served 1000000000 bytes`, and a different one on each run.

- All four goroutines run `total += size` on the same variable with no synchronisation.
- `total += size` is a load, an add and a store, so two goroutines can load the same value and both store their own sum: one addition is lost. On several cores this happens all the time, by an amount that depends on timing.
- It's a data race even on a run that prints the right total (for example on one core); the race detector reports it.
- Fix: sum each log into a local variable and add it to the total once, using `atomic.Int64` (`total.Add(sum)`) or a `sync.Mutex`; it then always prints `served 1000000000 bytes`.

## Rubric
1. It prints less than 1,000,000,000 bytes, and a different total on each run.
2. `total += size` is a separate load, add and store, so concurrent goroutines overwrite each other's additions and bytes are lost.
3. It is a data race whether or not bytes happen to be lost; the race detector reports it even when the total is right.
4. Fix: make the update to `total` synchronised (`atomic.Int64` or a `sync.Mutex`), ideally adding each goroutine's local sum once rather than every response.
