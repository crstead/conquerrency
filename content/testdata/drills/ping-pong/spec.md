Write `Play(n, ping, pong)`: two players take turns for `n` rounds, calling `ping(0)`, `pong(0)`, `ping(1)`, `pong(1)`, …, `ping(n-1)`, `pong(n-1)`, each call starting only after the previous one has returned.

- `Play` calls `ping` itself, without starting a goroutine for it; `pong` runs on a single goroutine that `Play` starts, the same one for every round.
- Hand the turn over with unbuffered channels (`make(chan T)`): no buffered channels and nothing from `sync`. The handover is also what makes it safe for `ping` and `pong` to touch the same data without a lock.
- Return once `pong(n-1)` has returned, and don't leave the goroutine you started blocked: close the channel it's waiting on. `n` may be 0; then call neither.
