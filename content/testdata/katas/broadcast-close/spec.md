Write a `Gate`, a one-shot "go" signal for any number of goroutines: `NewGate()` returns a gate that isn't open yet, `Wait()` blocks until the gate is opened, and `Open()` opens it.

- `Open` releases every goroutine blocked in `Wait` at once, however many there are, and any `Wait` after that returns straight away.
- Signal by closing a channel (`chan struct{}`) made in `NewGate`; `Wait` receives from it. No sends, no `sync.Cond` or mutex, no atomics: waiting goroutines block on the channel, they don't poll.
- `Open` never blocks, even with nobody waiting. It is called at most once per `Gate`.
- Two `Gate`s are independent.
