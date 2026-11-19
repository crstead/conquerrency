When the deadline wins the `select`, `Call` returns, and nothing will ever receive from `ch` again. The goroutine is still running `f`.

When `f` finishes, the goroutine tries `ch <- f()` on an unbuffered channel, which needs a receiver at the same moment, and there will never be one. It blocks forever: a goroutine leak, one for every call that times out.

`Call` itself returns the right thing at the right time, which is why the bug is easy to miss.

The fix is to give the one result somewhere to go: `make(chan int, 1)`. A buffered send blocks only when the buffer is full, so the send completes whether or not `Call` is still waiting, and the goroutine exits. One sender needs one slot.

Tempting fixes that fail:

- Closing `ch` when the deadline passes: closing doesn't release a sender, and the late send panics with "send on closed channel".
- Receiving from `ch` in the timeout case to unblock the sender: nothing leaks, but `Call` now waits for `f` however long it takes, so the deadline means nothing.

## Rubric
1. Once the deadline wins, nothing ever receives from `ch` again, so when `f` finishes the goroutine blocks forever on its send to the unbuffered channel: it leaks, one goroutine per timed-out call.
2. A buffer of 1 lets that single send complete with no receiver, so the goroutine always exits, whether `Call` took the result or gave up.
3. Closing `ch` on timeout makes the late send panic, and receiving from `ch` before returning waits for `f`, defeating the timeout.
