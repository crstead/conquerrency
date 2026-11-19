Write `Debounce(in, quiet, f)`: it receives events from `in` and collapses each burst into one call of `f` with the burst's last event, made once `quiet` has passed with no new event. It returns once `in` is closed.

- Each event restarts the quiet period: with `quiet` = 1s and events at 0s, 0.5s and 1s, `f` is called once, at 2s, with the event from 1s.
- After a call, nothing happens until the next event; a new burst gets its own call.
- When `in` is closed while an event is still waiting for its quiet period, call `f` with it straight away, then return. If nothing is waiting, just return.
- Call `f` from `Debounce`'s own goroutine, never concurrently with itself.
- Use one `time.Timer`, made once and `Reset` for each event, and stopped when you return. No `time.After`, `time.AfterFunc` or `time.Sleep`.
