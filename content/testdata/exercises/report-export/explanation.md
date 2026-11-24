The `recover` is in the right goroutine but in the wrong place. When `render` panics, the panic unwinds `Export` straight past the rest of its body: past the `delete`, past `close(c.done)` and past the `return`. The deferred function then recovers and gives the caller that ran the render an error. That caller is fine. Everyone else isn't:

- Callers already waiting on `<-c.done` wait for ever: nothing will ever close it.
- The call is still in the map, so every later `Export` of that month finds it and joins the wait. One bad month of sales data hangs every request for that report until the service is restarted, even after the data is corrected, and each hung request holds a goroutine (and, in a web server, a connection).

The panic has to become the shared call's result, just like an error, so that the end of the call happens however `render` ended. The simplest way is to recover around `render` alone, and keep the end of the call unconditional:

```go
c.pdf, c.err = e.safeRender(month) // recovers, returning ErrRenderFailed

e.mu.Lock()
delete(e.calls, month)
e.mu.Unlock()
close(c.done)
return c.pdf, c.err
```

Equivalently, a single deferred function can recover into `c.err` and then always delete the call and close `done`. What matters is that the three things happen on every path: the result (or the panic's error) is stored in the call, the call leaves the map, and `done` is closed. `golang.org/x/sync/singleflight` doesn't leave waiters hanging either, though it chooses differently: it passes the panic on, re-panicking in every caller that shared the call.

Tempting fixes that fail:

- Releasing the waiters with the panic's error, but only on the panic path, and not deleting the call. Nobody hangs, but every later export of that month gets the old error: the panic is remembered for ever.
- Deleting and closing in a `defer` but setting the error only in the named result. The waiters wake up, but `c.err` is still nil and `c.pdf` empty, so they get an empty report with no error, which is worse than a hang: a manager downloads a blank PDF.

## Rubric
1. When `render` panics, `Export` unwinds past the `delete` and `close(c.done)`: the recover only gives an error to the caller that ran the render.
2. So the callers waiting on `done` block for ever, and since the call stays in the map, every later export of that month hangs too, even after the data is fixed.
3. Fix: turn the panic into the shared call's error (recover around `render`, storing it in `c.err`), and always delete the call and close `done` however the render ended, so every caller gets `ErrRenderFailed` and the next export renders again.
