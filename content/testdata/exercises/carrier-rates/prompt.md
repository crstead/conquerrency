An online shop shows the cheapest shipping rate at checkout. A `Shopper` asks every carrier's rate API for a quote at once and picks the cheapest. Each carrier has its own circuit breaker, so that a carrier whose API is down is left alone for a while instead of being asked on every checkout.

## Your task
The example test fails: once a broken carrier's cool-down has passed, every checkout that comes in while the first one is still waiting on that carrier asks it too, so a carrier that's just coming back gets a flood of requests. Fix `Shopper` so it meets the requirements below.

## Requirements
- `Cheapest` is called from many checkouts at once. It asks every carrier whose breaker lets the request through, all at the same time, and returns the cheapest quote, or `ErrNoQuote` if none answered.
- After 3 failed quotes in a row from a carrier, its breaker opens: that carrier isn't asked at all for 30 seconds. A successful quote resets the count.
- **Once the 30 seconds have passed, exactly one quote goes to the carrier as a trial; until it ends, every other checkout leaves that carrier out.** If the trial succeeds, the breaker closes with its count at 0; if it fails, the breaker opens again for 30 seconds from when the trial failed.
- A quote that started before the carrier's breaker opened changes nothing when it ends.
- While a carrier's breaker is closed, quotes to it run at the same time; a slow carrier never holds up quotes from the others.
