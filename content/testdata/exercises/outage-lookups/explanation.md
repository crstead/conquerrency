While the backend is down, each lookup's goroutine waits in `get` on `<-b.up`, and after a millisecond the `select` in `lookup` takes the timeout case. All 100 lookups fail, so `failed` is 100.

When `close(b.up)` brings the backend back, all 100 goroutines wake up with an answer and try `ch <- ...`. Each `ch` is unbuffered, so the send needs a receiver, and the only receiver was the `select` in a `lookup` that returned long ago. Every one of them blocks forever.

Recovery doesn't release them; it moves them from waiting on the backend to waiting on a send that can never complete.

The comment is wrong. The garbage collector never frees a goroutine, however blocked it is and even when nothing else can reach the channel it is blocked on.

A blocked goroutine is still part of the program: its stack and everything it refers to, including its channel, stay in memory. So `runtime.NumGoroutine()` counts main plus the 100 stuck goroutines, and the program prints `100 101`.

More collections or more waiting don't change that number. In a long-running server, every timed-out request during an outage would leave one goroutine behind for good.

The fix is in `lookup`: give the one answer somewhere to go with `make(chan int, 1)`, so the late send completes and the goroutine exits. (Equivalently, cancel a context when `lookup` returns and have the goroutine `select` between sending and `<-ctx.Done()`.) The program then prints `100 1`.

Neither fix shortens the outage itself: until the backend is back, each goroutine is still waiting in `get`, so for that one would need `get` to accept a context too.

## Answer
It prints `100 101`.

- Every lookup times out while the backend is down, so 100 fail.
- When the backend comes back, each of the 100 goroutines gets its answer and blocks forever sending it on its unbuffered `ch`, because the `lookup` that would have received it has already returned.
- The comment is wrong: the garbage collector never frees goroutines, blocked or not, even if nothing else refers to their channel, so `NumGoroutine` counts main plus 100 leaked goroutines.
- Fix: `ch := make(chan int, 1)` in `lookup` (or a context cancelled when `lookup` returns, with the goroutine selecting on the send and `ctx.Done()`), so the late send completes and the goroutine exits; the program then prints `100 1`.

## Rubric
1. It prints `100 101`: all 100 lookups time out, and `NumGoroutine` counts main plus one goroutine per timed-out lookup.
2. When the backend recovers, each goroutine blocks forever sending its answer on an unbuffered channel whose only receiver, the `lookup` call, has already returned.
3. The garbage collector never frees a goroutine, even one blocked on a channel nothing else can reach; the goroutine, its stack and its channel stay in memory for the life of the program.
4. A buffer of 1 (or selecting on a context that `lookup` cancels on return) lets each late goroutine finish, and the program then prints `100 1`.
