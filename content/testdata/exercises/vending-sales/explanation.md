`Close` does its work inside `closeOnce.Do`, and that work uploads the remaining sales with `send`. When that upload fails, `send` does what it does for every failed upload: it calls `r.Close()`. That second `Close` runs on the same goroutine, *inside* the first `Do`, and calls `closeOnce.Do` again. The `Once` isn't done yet, because the function that's running it hasn't returned. So the inner call waits for the outer one to finish, and the outer one is waiting for the inner one to return. The documentation says it plainly: if `f` calls `Do` on the same `Once`, it deadlocks. The machine hangs on shutdown exactly when head office is rejecting its sales, and the watchdog's `Close` then hangs too, waiting on the same `Once`.

Nothing in the happy path shows it. A failure in a batch upload made by `Add` is fine: its `Close` isn't inside `Do`, unless that `Close`'s own final upload fails as well.

Fix it by making sure the function passed to `Do` can never reach `Close`. Upload the remaining sales directly rather than through `send`:

```go
if len(rest) > 0 {
	r.closeErr = r.upload(rest)
}
```

That is all the close path needs: the recorder is already being closed, so there's nothing more for a failure to do. The `Once` stays, because it's what makes `Close` safe to call many times and makes a late `Close` wait for the first to finish. Afterwards, every `Close` reads `closeErr` safely, since everything the function wrote happens before any `Do` returns.

Tempting fixes that fail:

- **An `atomic.Bool` with `CompareAndSwap` instead of the `Once`**: the inner call no longer deadlocks, but a `Close` that loses the swap returns at once, before the final upload has finished, with whatever `closeErr` holds. That's a data race with the winner's write, and usually the wrong answer.
- **`go r.Close()` in `send`**: no deadlock, but the failing call returns before the recorder is closed, so the next `Add` is still accepted and its sale is buffered in a recorder that's about to shut down.
- **A mutex held for the whole of `Close`** instead of the `Once`: Go's mutexes aren't re-entrant either. The inner `Close` waits for the lock its own caller holds, the same deadlock.

## Rubric
1. When the final upload in `Close` fails, `send` calls `Close` again from inside `closeOnce.Do`; a `Do` called from within its own function waits for that function to return, so it deadlocks, and every later `Close` waits on the same `Once`.
2. Fix: the function passed to `Do` must never reach `Close` again, e.g. upload the remaining sales with `r.upload` directly instead of `send`; keep the `Once`, so repeated and concurrent `Close` calls wait for the first and all return its result.
3. A `CompareAndSwap` flag lets a second `Close` return before the final upload has finished (and races on `closeErr`); `go r.Close()` leaves the recorder open after the failing call returns; a mutex isn't re-entrant either.
