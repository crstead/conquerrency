Write `ReadUntilIdle(in, idle)`: it receives values from `in` and returns them, in order, once `in` is closed or once `idle` has passed with nothing received, whichever comes first. The second result says which: `true` if it stopped because `in` went idle, `false` if `in` was closed.

- The idle period restarts with each value: with `idle` = 2s and values at 1s, 2s and 3s, it returns at 5s.
- Make one `time.NewTimer(idle)` before the loop, `Reset` it to `idle` after each value, and stop it when you return (`defer t.Stop()`). No `time.After`, `time.Sleep` or new timers inside the loop.
- If `in` goes idle straight away, return after `idle` with no values (an empty or nil slice) and `true`.
