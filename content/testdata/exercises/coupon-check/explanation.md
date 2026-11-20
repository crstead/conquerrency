`firstValid` returns from inside its `range results` as soon as it sees `SPRING25`, and nothing tells the rest of the pool that nobody is listening any more.

Every channel here is unbuffered, so a send needs a receiver at that moment:

- Each of the 4 workers goes on taking codes. It checks one, then blocks forever on `results <- ...`, because the only receiver was the loop in `firstValid`, which has returned.
- The feeder goroutine has 28 more codes to hand out. Once all 4 workers are stuck on their result sends, nobody receives from `jobs`, so it blocks forever on `jobs <- c` and never reaches `close(jobs)`.
- The closer is waiting in `wg.Wait` for workers that will never return, so it never closes `results`.

That's 6 goroutines left behind for good, plus `main`: `runtime.NumGoroutine()` is 7 and the program prints `first valid: SPRING25` and `goroutines: 7`. Waiting longer doesn't change the number, and the garbage collector never frees a blocked goroutine. On a long-running server each checkout leaves 6 more behind, along with the channels and everything they refer to.

The number doesn't depend on timing: `SPRING25` is second in the list, so it's found long before the 30 codes run out, and every worker that's still running ends up holding a verdict nobody takes.

Returning early is fine, but it has to be announced. Make a `done` channel and `defer close(done)` in `firstValid` (or derive a context and `defer cancel()`), and let every blocking send in the pool give up when it's closed:

```go
select {
case jobs <- c:
case <-done:
	return
}
```

in the feeder (whose `close(jobs)` then belongs in a `defer`, or isn't needed at all once the workers also watch `done`), and

```go
select {
case results <- verdict{c, valid(c)}:
case <-done:
	return
}
```

in each worker. When `firstValid` returns, the close wakes the feeder and every worker, the workers' returns let `wg.Wait` return, and the closer closes `results` and exits. The program then prints `first valid: SPRING25` and `goroutines: 1`.

Buffering `results` with `len(codes)` also leaves nothing behind, because no send then blocks, but every code is still checked after the answer is known, and the buffer has to be as big as the input.

## Answer
It prints `first valid: SPRING25` and `goroutines: 7`.

- `firstValid` returns as soon as it receives the valid verdict, and nothing tells the pool.
- Each of the 4 workers takes another code, checks it and blocks forever sending its verdict on the unbuffered `results`, which nobody receives any more.
- The feeder blocks forever sending the next code on `jobs`, since every worker is stuck, so `close(jobs)` never happens; the closer blocks forever in `wg.Wait`.
- That's 6 goroutines that never finish (the garbage collector doesn't free blocked goroutines) plus `main`: 7.
- Fix: a `done` channel closed by `defer` in `firstValid` (or a context cancelled on return), with the feeder's send and each worker's send in a `select` that also returns on `<-done`; it then prints `goroutines: 1`.

## Rubric
1. It prints `first valid: SPRING25` and `goroutines: 7`: main plus 6 goroutines left behind.
2. The 4 workers are blocked forever sending verdicts on `results`, whose only receiver has returned, and so the feeder is blocked forever sending the next code on `jobs`.
3. The closer is blocked forever in `wg.Wait` because no worker returns; none of the 6 ever finishes, and nothing frees them.
4. Fix: close a `done` channel (or cancel a context) when `firstValid` returns, and make every blocking send in the feeder and the workers a `select` that also returns on it; it then prints `goroutines: 1`.
