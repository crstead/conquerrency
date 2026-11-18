Both channels are unbuffered, so every send waits for a matching receive.

The server receives request 1 (main's first send completes) and computes 2. It then tries `r.reply <- 2`, but main isn't receiving from `reply`; it has moved on to sending request 2.

That send needs the server to be at `range reqs`, but the server is stuck on its reply send. Each goroutine is waiting for the other, nothing else can make progress, and the runtime aborts with `fatal error: all goroutines are asleep - deadlock!`.

Any change that lets one of the two blocked sends complete breaks the cycle:

- `reply := make(chan int, 1)`: the server parks 2 in the buffer, loops round and receives request 2, then waits to send 4 until main has taken 2 from the buffer.
- `reqs := make(chan request, 1)`: request 2 sits in the buffer while main moves on to receive the first reply.
- Receive the first reply before sending the second request.

Results arrive in order either way, so it prints `2 4`.

## Answer
It deadlocks: the program crashes with `fatal error: all goroutines are asleep - deadlock!`.

- The server has received request 1 and is blocked sending 2 on the unbuffered `reply`, because main isn't receiving yet.
- Main is blocked sending request 2 on the unbuffered `reqs`, because the server isn't receiving while it's stuck.
- Smallest fix: `reply := make(chan int, 1)` (a buffer of 1 on `reqs` also works, as does receiving the first reply before sending the second request).

## Rubric
1. It deadlocks; the runtime reports that all goroutines are asleep.
2. The server has taken request 1 and is blocked sending its reply, because main isn't receiving from `reply` yet.
3. Main is blocked sending request 2, because the server is stuck in that reply send and not receiving: each waits on the other.
4. A buffer of 1 on `reply` (or `reqs`) lets one send complete with no receiver ready and breaks the cycle; receiving the first reply before sending the second also works.
