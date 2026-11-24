A restaurant chain's kitchen display takes orders from the waiters' tablets. Each tablet calls `Submit` with a ticket; a fixed set of `stations` cook the tickets in turn from a bounded rail, and when the rail is full `Submit` waits for room, so the tablets slow down rather than lose orders. At closing time the manager's app calls `Close` with a deadline: no more tickets are taken, the kitchen finishes what it accepted, and at the deadline whatever hasn't been started is dropped.

## Your task
There is a bug in `Kitchen`. Fix it so it meets the requirements below.

## Requirements
- `Submit` puts the ticket on the rail and returns nil, waiting while the rail is full. If `ctx` is done while it waits, it returns `ctx.Err()`; once `Close` has been called it returns `ErrClosed`.
- **A `Submit` still waiting when `Close` is called returns promptly: nil if its ticket was accepted, else `ErrClosed`.** Every ticket for which `Submit` returned nil is cooked before `Close` returns, unless the deadline comes first.
- `Close` lets the stations cook every accepted ticket and returns nil once they have.
- If `ctx` is done first, `Close` cancels the cooking context, tickets not yet started are dropped without being cooked, and it returns `ctx.Err()` once the stations have stopped. When `Close` returns, nothing `Kitchen` started is running. `Close` is called once.
