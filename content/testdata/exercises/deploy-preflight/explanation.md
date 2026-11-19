The checks finish in order: `disk` at 10ms, `dns` at 60ms, `certs` at 110ms and `migrations` at 160ms. `preflight` receives `disk`'s nil, then `dns`'s error, and returns it. So the first line is `preflight: dns: no such host`.

Returning ends the receive loop, and nothing tells the checks. Nothing will ever receive from `errs` again.

`certs` and `migrations` finish later and try `errs <- c.run()`. `errs` is unbuffered, so each send needs a receiver at the same moment, and there will never be one. Both block forever: they leak.

By the time `main` prints, every check has finished, so `NumGoroutine` counts main plus the two stuck goroutines: `goroutines: 3`. `main` exits straight after, which hides the leak here; in a long-running deploy service, every failed preflight would leave goroutines behind.

The fix is to give every result somewhere to go: `make(chan error, len(checks))`. A buffered send completes without a receiver while there is room, and with one slot per check there always is, so every goroutine exits whether or not `preflight` is still listening. The program then prints `goroutines: 1`.

Alternatively, cancel a context when `preflight` returns and have each goroutine `select` between sending its result and `<-ctx.Done()`.

## Answer
It prints `preflight: dns: no such host` then `goroutines: 3`.

- `disk` (10ms) passes and `dns` (60ms) fails, so `preflight` returns the `dns` error and stops receiving.
- `certs` (110ms) and `migrations` (160ms) then block forever on `errs <- c.run()`: `errs` is unbuffered and nothing will receive from it again.
- `NumGoroutine` counts main plus those two leaked goroutines.
- Fix: `make(chan error, len(checks))` (or a context cancelled when `preflight` returns, with each sender selecting on the send and `ctx.Done()`), so every late send completes; it then prints `goroutines: 1`.

## Rubric
1. It prints `preflight: dns: no such host` and `goroutines: 3`.
2. After `preflight` returns on the `dns` error, the `certs` and `migrations` goroutines block forever sending on the unbuffered `errs`, because nothing receives from it again; `NumGoroutine` counts main plus those two.
3. A buffer of `len(checks)` (or a context cancelled on return, with each sender selecting on `ctx.Done()`) lets every late send complete, and the program then prints `goroutines: 1`.
