Eight goroutines run `counts[w]++` on the same map with no synchronisation. Go maps aren't safe for concurrent use: a write can be moving entries around while another goroutine is in the middle of its own write.

The runtime has a cheap built-in check for this. A map write sets a "writing" flag, and a write (or read) that finds the flag already set aborts the whole program with `fatal error: concurrent map writes` (or `concurrent map read and map write`), followed by goroutine stack traces and exit status 2.

With 8 goroutines each making 18,000 writes to one map, on a multi-core machine this happens on practically every run, so the program prints nothing: no count, and no `recovered:` line.

The `recover` doesn't help. It only stops panics, and this is not a panic but a fatal error, which can't be recovered. The runtime gives up on the whole process because the map may already be corrupt, and no deferred function runs.

The check is a best-effort crash, not a guarantee. It only fires when two accesses actually overlap in time. On a single core (`GOMAXPROCS=1`) the goroutines happen not to overlap, and this program runs to completion and prints the right answer, 32000.

The race detector works differently, and only in a program built with `-race`: it tracks which accesses are ordered by synchronisation, not when they happen, so it reports conflicting accesses that weren't ordered even if they didn't overlap in time. (It remembers a limited history of accesses, so it can still miss some.)

With `-race`, `/run` prints `WARNING: DATA RACE` reports, and usually still crashes with the fatal error afterwards; when it doesn't, the program finishes and exits with status 66 because races were reported.

The fix is to make the map writes mutually exclusive: add a `sync.Mutex` and hold it around `counts[w]++`. Alternatively, have each goroutine count into its own map and merge the maps after `wg.Wait`. Either way it prints `32000` and the race detector is silent.

## Answer
It crashes: the runtime aborts with `fatal error: concurrent map writes` (exit status 2) and prints no count.

- Several goroutines write to the shared `counts` map at the same time with no synchronisation, and the runtime detects overlapping map writes.
- The `recover` doesn't help, because this is a fatal error, not a panic, and fatal errors can't be recovered; nothing prints `recovered:`.
- The runtime check only fires when writes actually overlap, so it isn't guaranteed (on one core the program finishes), whereas the race detector (`-race`) reports unsynchronised accesses even when they didn't overlap.
- Fix: guard `counts[w]++` with a `sync.Mutex` (or count into a map per goroutine and merge after `wg.Wait`); it then prints `32000`.

## Rubric
1. It crashes with the runtime's `fatal error: concurrent map writes` because several goroutines write the shared map with no synchronisation; it prints no count.
2. `recover` doesn't help: concurrent map writes cause a fatal error, not a panic, and a fatal error can't be recovered.
3. The runtime check only catches writes that actually overlap, so it isn't guaranteed to fire; the race detector (`-race`) reports the unsynchronised accesses even when they didn't overlap.
4. Guarding `counts[w]++` with a `sync.Mutex` (or giving each goroutine its own map and merging after `wg.Wait`) fixes it; it then prints `32000`.
