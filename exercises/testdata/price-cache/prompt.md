## What it should do
`Cache` sits in front of a slow pricing service. Many request handlers call `Price` at the same time, often for the same product, and the pricing service is called **at most once per sku**.

It's fine for callers to wait while a fetch is in progress.

Every access to the map is already done with the mutex held.

## What goes wrong
The example test fails.

## Your task
Fix `Price` so it does everything its comments promise.
