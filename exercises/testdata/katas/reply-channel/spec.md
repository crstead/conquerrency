Write both ends of a request/response exchange with a server goroutine. A `Request` (given) carries a number `N` and the `Reply` channel its answer goes back on.

- `Serve(reqs, f)` is the server loop, run on its own goroutine by the caller: it takes requests from `reqs` one at a time, in order, and sends `f(N)` on each request's `Reply`. It returns once `reqs` is closed.
- `Call(ctx, reqs, n)` makes a new reply channel for this call alone, sends a `Request` for `n` on `reqs`, and returns the answer and nil.
- `Call` gives up, returning 0 and `ctx.Err()`, if `ctx` is done while it waits, either for the server to take the request or for the answer.
- A caller that gave up never reads its reply channel, yet the server must not get stuck on it: make each reply channel buffered with room for exactly one answer, so the server's send never blocks.
- Many goroutines call `Call` at once, and each gets the answer to its own request.
