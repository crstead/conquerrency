A send on a buffered channel completes without a receiver only while the buffer has room. `fastest` starts one sender per replica but receives exactly once, so a buffer is enough only if it can hold every answer that nobody receives: one fewer than the number of replicas.

First call, two replicas: `eu` answers after 10ms and `fastest` receives it, so it returns `eu/alice`. `us` answers at 60ms; its send goes into the empty buffer and its goroutine exits. Nothing is left behind, so for this call the comment is true.

Second call, three replicas: `us` answers first at 10ms and is received, so it returns `us/bob`. `ap` answers at 60ms and its send fills the buffer.

`eu` answers at 110ms, finds the buffer full, and blocks on `answers <- r.get(key)`. Nothing will ever receive from `answers` again, so it blocks forever: the goroutine leaks. With three replicas, one receive and one slot, it is always the last to answer that gets stuck.

The program prints `eu/alice us/bob`. `main` exits as soon as it has printed, so the leak isn't visible here; in a long-running server, every call with three or more replicas would leave goroutines behind, and they would pile up.

A buffer of 1 is right for exactly one sender, not for N. The fix is to give every sender room: `make(chan string, len(replicas))`.

One fewer would do for this code, but `len(replicas)` stays correct even if `fastest` later learns to give up before receiving anything, for example on a timeout.

Alternatively, pass a `context.Context`, cancel it when `fastest` returns, and have each goroutine `select` between sending its answer and `<-ctx.Done()`.

## Answer
It prints `eu/alice us/bob`.

- The first call is fine: `eu` (10ms) is received, and `us` (60ms) puts its answer in the buffer and exits.
- The second call leaks: `us` (10ms) is received, `ap` (60ms) fills the one-slot buffer, and `eu` (110ms) is left blocked forever on `answers <- r.get(key)`, because the buffer is full and nothing will ever receive from `answers` again.
- A buffer of 1 only covers one unreceived answer; with N replicas and one receive, N-1 answers need somewhere to go.
- Fix: `make(chan string, len(replicas))`, or cancel a context when `fastest` returns and have each sender `select` on the send and `ctx.Done()`.

## Rubric
1. It prints `eu/alice us/bob`.
2. The first call leaves nothing behind: one answer is received and the other fits in the buffer, so both goroutines exit.
3. The second call leaks the slowest replica, `eu`: `us` is received, `ap` fills the buffer, and `eu` blocks forever on its send because the buffer is full and nobody receives again.
4. The buffer must hold every answer that isn't received, so a capacity of `len(replicas)` fixes it (as does a context cancelled on return, with each sender selecting on `ctx.Done()`); a buffer of 1 only covers one extra sender.
