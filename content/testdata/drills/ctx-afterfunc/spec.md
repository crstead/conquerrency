Write `Read(ctx, conn, buf)`: it does one `conn.Read(buf)`, which takes no context, and makes it return early when `ctx` ends.

- Register the interruption with `context.AfterFunc(ctx, …)`: when `ctx` ends, set `conn`'s read deadline to now, which makes the blocked `Read` return. No goroutines or timers of your own.
- If the read finishes first, return its `n` and error as they are (data, `io.EOF`, …), and stop the AfterFunc so a later end of `ctx` leaves `conn` alone.
- If stopping it reports that it has already started, `ctx` ended during the read: wait until the AfterFunc has finished, clear the read deadline (set it to the zero `time.Time`), and return `n` with `ctx.Err()`.
- Either way, when `Read` returns, `conn` must be usable for the next read with no deadline left on it. `ctx` may already have ended when `Read` is called.
