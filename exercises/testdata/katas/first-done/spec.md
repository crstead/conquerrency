Write `Or(chans...)`, the "or-channel": it returns a channel that is closed as soon as any one of `chans` is closed.

- The inputs are done channels: nobody sends on them, they're only ever closed. Any number of them may be closed, in any order, at the same moment or never; until one is, the result stays open.
- Close the result exactly once, however many inputs close, and at the same moment.
- Once the result is closed, every goroutine `Or` started must end, even though the other inputs may never be closed.
- With no inputs, return a channel that is never closed (`nil` will do).
- A goroutine per input is fine: each waits for its input or for the result to close, and the first to see its input closed closes the result, guarded by a `sync.Once`.
