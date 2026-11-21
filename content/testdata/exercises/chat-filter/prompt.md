An online game streams its match chat to a spectator view, and one stage of the pipeline, `Filter`, stars out banned words on the way. The chat is a live feed that never ends; the spectator view cancels its context when the spectator leaves.

## Your task
The example test fails: when the spectator view stops reading and cancels, `Filter`'s goroutine is left behind. Fix `Filter` so it meets the requirements below.

## Requirements
- `Filter` returns its channel at once, and passes on every line from `in`, in order, filtered.
- The channel is closed once `in` is closed.
- **Once `ctx` is done, `Filter` stops and closes its channel straight away**, even if `in` stays open with nothing more on it, and even if nobody reads the channel any more.
