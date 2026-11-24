A SaaS company bills its customers per API call. Each API server records usage with a `Meter`, which posts it to the billing provider in batches. When a server shuts down (on every deploy), it calls `Close` and then exits.

## Your task
Finance has found that invoices undercount: API calls made in the seconds before a deploy are never billed. Fix `Meter` so it meets the requirements below.

## Requirements
- Usage is posted in batches of at most `size`: as soon as a batch is full, or `maxWait` after its first usage if it isn't full by then. `post` is never called with an empty batch, nor by two goroutines at once.
- `Record` is called from many goroutines at once, and doesn't wait for a post in progress (up to 128 usages may be queued).
- **When `Close` returns, every usage recorded before it has been posted**, and the meter's goroutine has finished. `Close` returns as soon as that's so.
- `Record` isn't called after `Close`.
