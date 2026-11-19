Write `Merge(ins...)`: it returns at once a single channel that carries every value received from any of the `ins` channels, and closes it once every one of them has been closed and drained.

- Forward from all inputs at the same time: a value on one input must come out even while the others are idle.
- Values from the same input come out in the order they were sent.
- With no inputs, the returned channel is simply closed.
- Track the forwarding goroutines with a `sync.WaitGroup`, and close the output from a goroutine that waits on it.
- The caller receives everything from the output until it's closed.
