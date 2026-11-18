## What it should do
`ForEach` runs `work` over a slice of items concurrently, but caps how many calls run at once.

- `work` is called exactly once for every item, in any order; `limit` is at least 1.
- **At no moment are more than `limit` calls to `work` running.**
- Whenever there are calls still waiting to start, `limit` calls are running: 10 one-second calls with a `limit` of 3 take 4 seconds.
- If there are fewer items than `limit`, they all run at once.
- `ForEach` returns once every call has finished; with no items it returns at once, without calling `work`.

## What goes wrong
Any call to `ForEach` with at least one item never returns.

## Your task
Fix `ForEach` so that:
- it returns
- it never has more than `limit` calls running at once
- it still runs `limit` calls side by side when there is enough work
