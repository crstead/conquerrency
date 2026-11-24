Write a send that can't be stranded, and a producer that uses it.

- `Send(ctx, ch, v)` sends `v` on `ch` and returns `nil`, waiting as long as it takes for a receiver (or for room in the buffer), unless `ctx` is done first: then it gives up and returns `ctx.Err()` without sending. Wait on both at once in one `select`; don't poll and don't check `ctx` only before sending.
- If `ctx` is already done and the send could also happen right away, either outcome is fine, but the result must be true: `nil` only if `v` was sent, an error only if it wasn't.
- `Produce(ctx, out, n)` sends `0, 1, …, n-1` on `out` in order, each with `Send`, and stops at the first one that fails, returning its error; otherwise it returns `nil`. Either way it closes `out` before returning, so a consumer ranging over `out` always finishes.
- In this Drill `ch` and `out` are never nil, and only `Produce` closes `out`.
