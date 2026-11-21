`TranscodeAll` is a three-stage pipeline: a feeder sends file names on `todo`, workers transcode them and send URLs on `urls`, and the collector gathers the URLs. The starter shuts it down from the wrong end.

On a cancel, the collector takes the `ctx.Done()` case and returns at once. In the example, two transcodes finished at 1s and two more are in progress; they finish at 2s, and their workers block forever on `urls <- url`, because the only receiver has gone. Those two clips are transcoded but not in the result: the work is lost. The feeder isn't told about the cancel either, so it blocks forever on `todo <- f` once the workers are stuck, and the goroutine that would close `urls` waits in `wg.Wait()` for good: in the example, four goroutines leaked per cancel.

Shutting down without losing work means stopping at the *source* and letting everything downstream drain:

- The feeder `select`s on `todo <- f` and `<-ctx.Done()`, and returns on the cancel. Its `defer close(todo)` ends the workers' `range todo` once they finish what they're doing.
- The workers check `ctx.Err()` before starting a transcode. When a worker becomes free just as the cancel happens, the feeder's `select` may have both cases ready and pick the send at random; the check stops that file from being transcoded anyway.
- The collector doesn't watch `ctx` at all: it ranges over `urls` until the closer goroutine closes it after `wg.Wait()`, which happens once every transcode in progress has finished. Because the collector always receives, the workers' plain sends always complete, so nothing blocks and no URL is dropped. Then it returns `got, ctx.Err()`.

The cancel stops new work at the source; the closes carry the shutdown down the pipeline, and each stage finishes what it has in hand.

Tempting fixes that fail:

- A buffer of `len(files)` on `urls`: the workers no longer block, but the collector still returns at the cancel without the URLs of the transcodes in progress, and the workers, never told, go on transcoding every remaining file after `TranscodeAll` has returned.
- Making every send a `select` with `ctx.Done()`: nothing leaks, but a worker that finishes a transcode after the cancel drops its URL, and the collector has already returned.
- Draining `urls` but leaving the feeder as it is: no URL is lost, but nothing stops new transcodes, so a cancelled run transcodes everything anyway.

## Rubric
1. The collector returns on the cancel, so transcodes in progress finish with nobody to receive their URLs: those clips are transcoded but missing from the result, and their workers block forever on `urls <- url`, with the feeder blocked on `todo` behind them.
2. To stop without losing work, only the source stops on the cancel: the feeder `select`s on `todo <- f` and `ctx.Done()` and closes `todo`, and workers don't start a transcode once `ctx` is done.
3. The collector drains: it ranges over `urls` until it's closed after `wg.Wait()`, then returns the URLs with `ctx.Err()`; returning early, or dropping URLs on the cancel, loses transcoded clips.
