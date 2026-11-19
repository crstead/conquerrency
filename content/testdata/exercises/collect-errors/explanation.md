A buffered channel doesn't remove blocking, it postpones it: a send completes without a receiver only while the buffer has room. `validateAll` doesn't receive anything until `wg.Wait` returns, so until then the buffer of 3 is the only place errors can go.

The first call has three negative records. All three error sends fit in the buffer, every goroutine finishes, `wg.Wait` returns, and the loop drains the buffer after `close`. It prints `3`. The ordering of goroutines doesn't matter; only the count of errors does.

The second call has four negative records. Three sends fill the buffer and the fourth blocks, whichever goroutine it happens to be.

That goroutine never calls `Done`, so `wg.Wait` never returns, so main never reaches the receiving loop that would make room. Every goroutine is blocked and the runtime aborts with `fatal error: all goroutines are asleep - deadlock!`.

It's deterministic: four sends into three slots with no receiver always leaves one stuck.

Two fixes work for any input:

- Size the buffer to the worst case: `make(chan error, len(records))`. Each goroutine sends at most once, so no send can find the buffer full.
- Receive while the goroutines are still sending: close the channel from a separate goroutine once `wg.Wait` returns (`go func() { wg.Wait(); close(errs) }()`), and have `validateAll` range over `errs` straight away. The buffer size then no longer matters.

Merely moving the receiving loop above `wg.Wait` doesn't work: `range errs` ends only when `errs` is closed, and the close comes after `wg.Wait`, so main now waits on the range forever.

## Answer
It prints `3` and then crashes with `fatal error: all goroutines are asleep - deadlock!`.

- The first call produces 3 errors, which all fit in the buffer of 3, so every goroutine finishes, `wg.Wait` returns and the errors are drained.
- The second call produces 4 errors: three fill the buffer, the fourth send blocks because nothing receives until after `wg.Wait`, that goroutine never calls `Done`, and `wg.Wait` blocks forever.
- Fix: `make(chan error, len(records))`, so every goroutine's single send always has room; or close `errs` from a goroutine that does `wg.Wait(); close(errs)` and range over `errs` in `validateAll` immediately, so receives happen while senders are still running.

## Rubric
1. The first call prints `3`: its three errors all fit in the buffer of 3, so no send blocks and `wg.Wait` returns.
2. The second call deadlocks (the runtime reports all goroutines asleep): the fourth error send finds the buffer full, and nothing receives until `wg.Wait` returns, which needs that blocked goroutine to finish; it happens on every run, not just sometimes.
3. A buffer only lets sends proceed without a receiver up to its capacity, so a fixed size is safe only if it is at least the number of sends made before anyone receives.
4. A working fix: a capacity of `len(records)`, or receiving concurrently by closing `errs` in a separate goroutine after `wg.Wait` and ranging over it immediately (simply moving the loop above `wg.Wait` deadlocks on the range instead).
