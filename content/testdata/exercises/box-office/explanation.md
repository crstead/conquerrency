`Hall` uses the owner-goroutine pattern: one goroutine, `serve`, is the only code that touches `sold`, and everyone else sends it a request. Each request carries its own reply channel, so the answer goes back to the customer who asked.

`serve` handles one request at a time. It reads and increments `sold` and sends the answer before it receives the next request. Two bookings therefore can never interleave, and no mutex is needed. The channel communication orders each request's handling after the previous one.

The 50 bookings get seats 1 to 40, each once, and then 0. The program prints `40 customers got a seat, 10 were turned away`.

`Sold` breaks the pattern. It reads `h.sold` directly, in the board's goroutine, while `serve` writes it in its own. Nothing orders the two accesses, so it's a data race. The race detector reports it on every run, and without it the board may show a stale or never-updating count: the memory model promises nothing about a racy read.

Being "only a read of an int" doesn't make it safe. The state is confined to the owner only if *every* access goes through the owner.

Make `Sold` a request too: for example a second channel `soldReqs chan chan int` that `serve` also receives from, in a `select` with `h.reqs`, answering with `reply <- h.sold`. (Or turn each request into a small struct with a kind field.) `Sold` then sends a reply channel and waits for the answer, like `Book`.

Keeping `sold` in a local variable of `serve` instead of a field makes this kind of mistake impossible: nothing else can even name it.

`Close` closes `h.reqs`, which ends `serve`'s `range`. A later `Book` sends on a closed channel, and that always panics: `panic: send on closed channel`. Closing the request channel is a quick way to stop an owner, but only when no caller can send any more. Otherwise callers need a separate way to learn that the owner has stopped, such as a `done` channel to `select` on.

## Answer
It prints `40 customers got a seat, 10 were turned away`.

- Only `serve` reads or writes `sold`, one request at a time, and each request gets its answer on its own reply channel, so every seat is sold once without a mutex.
- `Sold` reads `h.sold` from the board's goroutine while `serve` writes it: a data race (the race detector reports it). It must go through the owner too: a request with a reply channel that `serve` answers with the count.
- A `Book` after `Close` sends on the closed `h.reqs` and panics with `send on closed channel`.

## Rubric
1. It prints `40 customers got a seat, 10 were turned away`: only the `serve` goroutine touches `sold`, handling one request at a time and answering on each request's own reply channel, so no seat is sold twice.
2. `Sold` reads `h.sold` outside the owner while `serve` writes it, which is a data race; it must become a request answered by `serve` (e.g. a second request channel in a `select`), so every access goes through the owner.
3. `Book` after `Close` panics with `send on closed channel`, because `Close` closes the request channel the callers send on.
