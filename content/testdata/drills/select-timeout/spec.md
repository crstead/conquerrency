Write `Recv(ch, timeout)`: it receives one value from `ch`, but waits at most `timeout` for it.

- Use a `select` with two cases: the receive from `ch`, and a timer channel that fires after `timeout`.
- If a value arrives in time, return it with a nil error, straight away, without waiting out the timeout.
- If none arrives in time, return the zero value and `ErrTimeout` exactly when `timeout` has passed, and leave `ch` alone: a value sent later must still be there for the next receiver.
- In this Drill `ch` is never closed.
