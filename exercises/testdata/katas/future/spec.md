Write `Start(f)`: it runs `f()` in a new goroutine and returns at once with a channel on which that goroutine sends `f`'s one `Result` (its value and error) when `f` returns.

- Make the channel with a buffer of 1, so the goroutine's send never blocks: a caller that stops waiting, or never receives at all, mustn't leave the goroutine stuck for ever.
- Exactly one `Result` is sent. Closing the channel afterwards is allowed but not needed.
- Several futures run at the same time: `Start` never waits for `f`.
