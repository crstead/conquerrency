The shape is right: one goroutine per image sends on `names`, and a separate goroutine closes `names` after `wg.Wait`. The mistake is where `wg.Add(1)` is.

A `go` statement only creates a goroutine; nothing says when it starts running. `thumbnails` starts four producers and the closer in quick succession and returns, and nothing makes any producer's `wg.Add(1)` happen before the closer's `wg.Wait`.

`wg.Wait` returns as soon as it sees a counter of 0. If the closer gets there before any producer has run, the counter is 0, so it returns at once and closes `names` while all four thumbnails are still to be sent.

It can also get there after some producers have added, sent and called `Done`, but before the others have started: the counter is back at 0, and it closes early just the same.

What happens next depends on timing, so the output changes from run to run:

- `made 0 thumbnails`, the most common outcome: the close comes before any send, main's range ends at once, and main prints and exits before the producers get to send. On one CPU (`GOMAXPROCS=1`) it printed this on every run when this exercise was verified.
- `made 1`, `2` or `3 thumbnails`: some producers sent before the close and the rest hadn't started.
- `made 4 thumbnails`: every producer happened to call `wg.Add(1)` before the closer called `wg.Wait`. This is common on a machine with several CPUs, which is why the bug can survive a few test runs.
- A crash: `panic: send on closed channel`, when a producer sends after the close before main has exited. The `WaitGroup` can also detect the misuse itself and panic with `sync: WaitGroup is reused before previous Wait has returned` or `sync: WaitGroup misuse: Add called concurrently with Wait`.

The race detector catches it even on runs that print `made 4 thumbnails`: it reports a producer's `wg.Add` racing with the closer's `wg.Wait` and, when the channel is closed early, the close racing with a send. `go vet` points at the cause directly: "WaitGroup.Add called from inside new goroutine".

The rule is that `Add` must happen before anything can `Wait`, so call it in the goroutine that starts the others, before the `go` statement: `wg.Add(1)` just before `go func() {` (or `wg.Add(len(images))` before the loop).

Since Go 1.25, `wg.Go(func() { names <- thumbnail(img) })` does exactly that: it adds 1, then starts the goroutine, and calls `Done` when the function returns.

The counter is then 4 before the closer starts, `wg.Wait` returns only after all four sends, and the program always prints `made 4 thumbnails`.

## Answer
It's not the same on every run. Usually it prints `made 0 thumbnails`; it can also print 1, 2, 3 or 4, or crash with `panic: send on closed channel` (or a `sync: WaitGroup` misuse panic).

- `wg.Add(1)` runs inside each new goroutine, so nothing makes it happen before the closer's `wg.Wait`.
- When the closer runs first (or after some producers have finished but before the others start), `wg.Wait` sees a counter of 0, returns at once, and `names` is closed early.
- Main's range then ends early and it prints a count below 4, usually exiting before the producers even send; a producer that does send after the close panics.
- Fix: call `wg.Add(1)` before the `go` statement (or `wg.Add(len(images))` before the loop), or use `wg.Go(func() { names <- thumbnail(img) })`; it then always prints `made 4 thumbnails`.

## Rubric
1. The output varies between runs: usually `made 0 thumbnails`, sometimes another count up to 4, and sometimes a panic such as "send on closed channel".
2. `wg.Add(1)` runs inside the new goroutines, so nothing orders it before the closer's `wg.Wait`; when `wg.Wait` sees a counter of 0 it returns at once and `names` is closed while producers still have thumbnails to send.
3. The early close ends main's range early, so it counts fewer than 4 (often 0, exiting before the producers send), and a producer that sends after the close panics with "send on closed channel".
4. Fix: call `wg.Add` before the `go` statement (or use `wg.Go`, which adds before starting the goroutine); it then always prints `made 4 thumbnails`.
