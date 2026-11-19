Write `Every(d, tick)`: it starts one goroutine that calls `tick()` every `d` (first at `d`, then `2d`, `3d`, …) and returns at once with a `stop` function. `stop()` ends the loop and returns only once the goroutine has exited, so no `tick` is running or will run after `stop` returns; if a `tick` is in progress, `stop` waits for it to finish.

- Use a `time.NewTicker` and stop it (`defer ticker.Stop()`) when the loop exits. No `time.Tick`, `time.Sleep` or `time.After`.
- The loop is a `select` over the ticker's channel and a channel that `stop` closes; a second channel, closed by the goroutine as it exits, is what `stop` waits on.
- `stop` is called exactly once.
