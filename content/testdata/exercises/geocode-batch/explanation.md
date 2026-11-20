The worker's error handling looks routine, report the error and `return`, but in a worker pool `return` doesn't skip one job: it removes a worker from the pool for good. Each unknown address takes one worker with it.

Which addresses are looked up doesn't depend on scheduling, even though which worker takes which address does:

- The feeder hands out addresses strictly in list order, and only to a worker that's still running.
- A worker that took an unknown address never takes another one, so the three unknown addresses (the 3rd, 5th and 7th) are taken by three different workers.
- Once the 7th has been taken, all three workers have either quit or are about to, and none of them will take another address. Before that, a worker that hadn't hit an unknown address yet was always still there to take the next one.

So exactly the first 7 addresses are looked up, on every run: 4 found and 3 failed. When the third worker quits, the `WaitGroup` reaches 0, the closer closes `results`, and the range in `geocodeAll` ends normally. Nothing looks wrong to the caller, but the last 3 addresses were never looked up.

The feeder is the one left behind. It's trying to send the 8th address on `jobs`, and there's no worker left to receive it, so it blocks forever and never reaches `close(jobs)`. Everything else has finished, so `runtime.NumGoroutine()` counts main and the feeder: the program prints `found 4, failed 3` and `goroutines: 2`.

With only two unknown addresses the batch would complete, but the last worker alone would do the rest of it. In general the pool shrinks with every failure, and once failures reach the number of workers, the work stops and the feeder is stuck.

A worker should outlive a failing job: report the error and go on to the next address. The smallest fix is `continue` instead of `return` (or put the success send in an `else`). Then all 10 addresses are looked up, the feeder sends them all and closes `jobs`, the workers' ranges end, and the program prints `found 7, failed 3` and `goroutines: 1`.

## Answer
It prints `found 4, failed 3` and `goroutines: 2`, on every run.

- Each worker that gets an unknown address sends the error and returns, leaving the pool for good.
- The feeder hands out addresses in order to running workers only, and the three unknown ones (3rd, 5th and 7th) take out three different workers, so exactly the first 7 addresses are looked up, whatever the scheduling.
- When the last worker returns, `wg.Wait` returns, `results` is closed and the range ends normally, so the 8th to 10th addresses are silently skipped.
- The feeder is left blocked forever sending the 8th address on `jobs`, with no worker to receive it, so `NumGoroutine` counts main and the feeder: 2.
- Fix: `continue` instead of `return` after sending the error, so a failure doesn't end the worker; it then prints `found 7, failed 3` and `goroutines: 1`.

## Rubric
1. It prints `found 4, failed 3` and `goroutines: 2`, the same on every run.
2. A worker that hits an unknown address returns, so each failure shrinks the pool for good; the three unknown addresses take out all three workers, and only the first 7 addresses (up to the third unknown one) are ever looked up, whatever the scheduling.
3. With no workers left, the results channel is closed and `geocodeAll` returns normally, but the feeder is blocked forever sending the 8th address and never closes `jobs`: that's the second goroutine.
4. Fix: keep the worker running after a failure (`continue` instead of `return`); all 10 are looked up and it prints `found 7, failed 3` and `goroutines: 1`.
