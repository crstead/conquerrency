## What it should do
A `Logger` writes log lines to an `io.Writer` from one background goroutine, so the request handlers that call `Log` don't wait for slow writes.

- `Log` is called from many goroutines at once, and handlers may still be calling it while `Close` runs.
- `Log` returns `nil` once it has queued the line. It doesn't wait for the write; it waits only when 64 lines are already queued.
- Once the `Logger` is closed, `Log` returns `ErrClosed` and the line is not written. After a caller gets `ErrClosed`, its later calls get `ErrClosed` too.
- Each caller's lines are written in the order it logged them, each followed by a newline.
- `Close` is called once, at shutdown. **When `Close` returns, every line `Log` accepted has been written**; no accepted line is ever dropped.

## What goes wrong
A `Log` after `Close` crashes the program.

## Your task
Fix `Logger` so it does everything its comments promise, however `Log` and `Close` overlap.
