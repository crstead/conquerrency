## What it should do
A `Cache` sits in front of a slow pricing service and remembers each price it has fetched.

- `Price` is called from many request handlers at once, often for the same sku.
- `Price(sku)` returns the price the pricing service gives for that sku.
- **The pricing service is called at most once per sku**, however many goroutines ask for it, even at the same moment.
- Every price is remembered, including a price of 0.
- Callers may wait while a fetch is in progress.

## What goes wrong
The example test fails.

## Your task
Fix `Price` so it does everything its comments promise.
