Write a circuit `Breaker`, safe for concurrent use: `New(threshold, coolDown)` returns one, closed, and `Call(f)` either runs `f` and returns its error unchanged, or refuses at once with `ErrOpen` without running `f`.

- Closed: every `Call` runs `f`. A success resets the count of consecutive failures; after `threshold` failures in a row the breaker opens.
- Open: `Call` returns `ErrOpen` until `coolDown` has passed since the breaker opened.
- Half-open: the first `Call` after the cool-down runs `f` as a trial, while any other `Call` gets `ErrOpen` until the trial ends. If the trial succeeds, the breaker closes with its failure count at 0; if it fails, the breaker opens again, and the cool-down starts over from when the trial ended.
- A `Call` that started while closed but ends after the breaker has left the closed state doesn't change anything.
- Guard the state with a `sync.Mutex`, but never hold it while `f` runs: calls in the closed state run `f` at the same time. Read the time with `time.Now` (the tests run under `testing/synctest`, with a fake clock).
