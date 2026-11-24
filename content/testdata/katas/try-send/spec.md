Write a non-blocking send and a non-blocking receive, each a `select` with a `default` case.

- `TrySend(ch, v)` sends `v` if the send can happen right now (there's room in the buffer, or a receiver is already waiting) and returns `true`; otherwise it drops `v` and returns `false` at once.
- `TryRecv(ch)` receives a value if one can be had right now (one is buffered, or a sender is already waiting) and returns it with `true`; otherwise it returns the zero value and `false` at once.
- Neither ever blocks, whatever the channel: buffered, unbuffered or nil. Don't decide from `len(ch)` or `cap(ch)`: an unbuffered channel has neither, yet a send succeeds when a receiver is waiting.
- In this Drill `ch` is never closed.
