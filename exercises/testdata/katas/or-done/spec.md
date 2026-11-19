Write `OrDone(done, c)`: it returns an unbuffered channel and starts one goroutine that forwards each value from `c` to it, in order, so that a consumer can simply `range` over the result and still stop when `done` closes.

- When `c` is closed, close the output and end.
- When `done` is closed, close the output and end, whatever the goroutine is waiting on: a value from `c` (which may never come, and `c` may never be closed), or the consumer taking the last value (which may never happen either). A value it was waiting to send when `done` closed is dropped, not sent.
- Nobody sends on `done`; it is only ever closed.
