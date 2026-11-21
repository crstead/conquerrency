Every night `Archive` copies a law firm's closed case folders to cold storage, a few at a time. If any copy fails, the rest of the run is pointless, so it should stop at once and report that failure; an operator can also cancel the run with a reason.

## Your task
There is a bug in `Archive`. Fix it so it meets the requirements below.

## Requirements
- Every folder is copied once, with `workers` copies running at a time.
- **At the first failed copy, `Archive` stops**: the copies still running are cancelled, no new copy starts, and once they have returned it returns an error wrapping that failure.
- If `ctx` is done first, it stops the same way and returns `context.Cause(ctx)`.
- When `Archive` returns, nothing it started is still running, however it stopped.
