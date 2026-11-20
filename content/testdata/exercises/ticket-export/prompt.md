A help desk exports its support tickets for an analytics team, with phone numbers and email addresses removed. `Redact` reads the tickets one at a time from a slow database cursor with `next`, and redacts them in a pool of `workers` goroutines. The export can be cancelled at any time.

## Your task
There is a bug in `Redact`. Fix it so it meets the requirements below.

## Requirements
- `Redact` returns its channel at once. `workers` is at least 1.
- Every ticket is read once and redacted once, by a pool of `workers` goroutines: **never more than `workers` redactions run at once**, and while tickets are waiting, `workers` redactions are running.
- Each redacted ticket is sent as soon as it's ready. The channel is closed right after the last ticket, so the caller can `range` over it.
- **Once `ctx` is done, the channel is closed as soon as any call to `next` or `redact` in progress has returned**, whether or not the caller is still receiving. Tickets may still arrive until then. If `ctx` is already done, the channel is closed at once.
- Once the channel is closed, nothing `Redact` started is left running.
