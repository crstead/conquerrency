`Allow` sends its request and then waits on its reply with a plain `<-r.reply`. That wait is safe only if every request that is sent will be answered. With a buffered request channel, it won't be: a successful send means the request is in the buffer, not that `serve` has it. And `serve` may return without ever taking it.

There are two ways a request ends up in the buffer with nobody left to take it:

- **Before Stop.** Requests are waiting in the buffer when `quit` is closed. `serve`'s `select` then has both cases ready, and `select` picks one at random, not in source order. Once it picks `quit`, `serve` returns, and the requests still in the buffer are never handled.
- **After Stop.** A client calls `Allow` after `serve` has returned. In `Allow`'s `select`, `<-q.quit` is ready, but so is `q.reqs <- r` whenever the buffer has room. Again it's a coin toss, and half the time the request goes into a buffer that no one will ever read.

Either way, that client waits on `<-r.reply` forever. `main` waits for every client in `wg.Wait`. With 32 clients each calling again after the stop, at least one is stranded on practically every run, and with nothing left running, the runtime aborts with `fatal error: all goroutines are asleep - deadlock!` without printing the count.

It's not guaranteed: if every coin toss favours `quit`, the program finishes and prints how many client calls were allowed before the stop (at most 320). But that's vanishingly rare.

The comment's reason for the buffer is the bug. An owner goroutine's request channel should be unbuffered: then a send can complete only at the moment `serve` receives it, and `serve` always replies to what it receives (on a reply channel with room for the answer, so it never blocks). After `quit` is closed and `serve` has returned, nobody receives, so the send case can never be ready, and `Allow` reliably gets `ErrStopped`. The program then always finishes and prints its count.

A different fix keeps the buffer but stops the reply wait from being unconditional:

```go
select {
case ok := <-r.reply:
	return ok, nil
case <-q.done:
	return false, ErrStopped
}
```

This releases stranded callers, though a request sent before `Stop` may then be reported as stopped even if `serve` answered it (both cases ready again). The buffer also buys nothing: callers wait for their reply anyway, so it never lets anyone get on sooner.

Draining the buffer in `serve` before returning doesn't fix it on its own: a request sent after the drain is stranded just the same.

## Answer
It almost always deadlocks (`fatal error: all goroutines are asleep - deadlock!`, nothing printed); very rarely it finishes and prints a count.

- `reqs` is buffered, so a successful send only puts the request in the buffer; `Allow` then waits on `<-r.reply` unconditionally.
- When `Stop` closes `quit`, `serve`'s `select` may pick `quit` while requests are still in the buffer, and those are never answered.
- After `serve` has returned, `Allow`'s `select` has both `q.reqs <- r` (buffer has room) and `<-q.quit` ready and picks at random, so a late request can go into the buffer that nobody will read.
- Each stranded client blocks forever on its reply, and `main` blocks in `wg.Wait`, so every goroutine is asleep.
- Fix: make `reqs` unbuffered; then a send completes only when `serve` receives it, and `serve` always replies, so after `Stop` the send can never complete and `Allow` returns `ErrStopped`. (Or wait for the reply in a `select` with `<-q.done`.)

## Rubric
1. It almost always deadlocks (all goroutines asleep, nothing printed): some client waits forever on its reply and `main` waits for it in `wg.Wait`; only if every random choice favours `quit` does it print a count.
2. With a buffered request channel, a successful send doesn't mean `serve` has the request: when both cases of a `select` are ready it picks at random, so `serve` can return with requests still buffered, and a call after `Stop` can put its request in the buffer instead of taking `quit`.
3. Fix: an unbuffered request channel, so a send completes only when `serve` receives it and `serve` always answers what it receives; after `Stop` the send can't complete and `Allow` returns `ErrStopped` (or select on the reply and `q.done`).
