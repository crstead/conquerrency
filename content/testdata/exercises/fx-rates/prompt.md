A travel site prices every holiday in the visitor's own currency, so each quote asks `Rates` for an exchange rate. Thousands of quotes a second ask for the same few pairs, so `Rates` makes concurrent requests for one pair share a single call to the rates provider instead of each calling it.

## Your task
The rates provider was down for two minutes this morning. It has been back up for hours, but every quote that needs EUR/USD still fails with the provider's error from the outage. Fix `Rates` so it meets the requirements below.

## Requirements
- Concurrent `Rate` calls for the same pair share one call to `fetch`: they all get its rate, or all get its error.
- Calls for different pairs don't wait for each other.
- **Once a call to `fetch` has finished, the next `Rate` for that pair calls `fetch` again**, whether the last call succeeded or failed: rates move all day.
- `Rate` is called from many goroutines at once.
