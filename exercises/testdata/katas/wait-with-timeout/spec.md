Write `WaitTimeout(wg, timeout)`: it waits for `wg` like `wg.Wait()`, but gives up after `timeout`. It returns `true` as soon as `wg`'s counter reaches zero, or `false` exactly when `timeout` passes first.

- `wg.Wait()` can't be interrupted, so call it in a goroutine of its own that signals when it returns, and `select` on that signal and on a timer.
- When `WaitTimeout` gives up, that goroutine must still be able to exit once `wg` does finish: it must never block for ever on a signal nobody will receive.
- If `wg`'s counter is already zero, return `true` at once.
- Don't change `wg` (no `Add` or `Done`), and don't poll it.
