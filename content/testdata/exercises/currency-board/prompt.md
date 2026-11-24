A bank shows live exchange rates on display boards in its branches, each board showing one currency pair, and on its website. A `Board` reads the market feed, keeps the latest rate of every pair for the website, and passes each rate on to the displays subscribed to its pair.

## Your task
The example test fails: when one branch's display freezes and stops reading, every other display stops updating too. Fix `Board` so it meets the requirements below.

## Requirements
- `Run` reads the feed until it's closed. `Latest`, `Subscribe` and unsubscribing are called from many goroutines while it runs.
- **A display that is slow, or has stopped reading, never holds up the feed, the other displays, `Latest`, `Subscribe` or unsubscribing.**
- A display that keeps up gets every rate for its pair, in order. **A display that falls behind gets the newest rate for its pair when it next reads**, never an older one.
- Unsubscribing stops deliveries and closes the display's channel; doing it twice is harmless.
- `Latest` returns the latest rate the feed sent for a pair.
