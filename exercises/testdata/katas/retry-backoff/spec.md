Write `Retry(ctx, attempts, base, op)`: it calls `op(ctx)` up to `attempts` times (at least 1), until a call returns nil, waiting longer before each new attempt: `base` before the second, `2*base` before the third, `4*base` before the fourth, and so on.

- Return nil as soon as `op` succeeds. After `attempts` failures, return the last error from `op` at once, without waiting again.
- If `ctx` is done while waiting between attempts, return `ctx.Err()` at once, without another attempt.
- With `base` of 1s, a call that fails three times then succeeds is called at 0s, 1s, 3s and 7s.
