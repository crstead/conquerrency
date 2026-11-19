Write a generator and its consumer.

- `Emit(items)` makes an unbuffered channel, starts a goroutine that sends each item on it in order and then closes it, and returns the channel at once (as receive-only) without waiting for anything to be received. The values are handed over one at a time as the consumer asks for them.
- `Collect(ch)` receives values from `ch` with a `for … range` loop until the channel is closed, and returns them in the order received. It works on any channel that its sender closes, not just one from `Emit`.
- `items` may be empty: the channel is then closed straight away and `Collect` returns an empty (possibly nil) slice.
