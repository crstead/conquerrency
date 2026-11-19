`ForEach` runs `work` over a slice of items concurrently, but caps how many calls run at once.

## Your task
Users report that `ForEach` never returns once it has any items. Fix it so it returns, never has more than `limit` calls running at once, and still runs `limit` calls side by side when there is enough work.

## Requirements
- `work` is called exactly once for every item, in any order; `limit` is at least 1.
- **At no moment are more than `limit` calls to `work` running.**
- Whenever there are calls still waiting to start, `limit` calls are running: 10 one-second calls with a `limit` of 3 take 4 seconds.
- If there are fewer items than `limit`, they all run at once.
- `ForEach` returns once every call has finished; with no items it returns at once, without calling `work`.
