A table is split into shards (slices of `Row`), and `Scan` finds the rows that `match` accepts across all of them.

## Your task
Users report that `Scan` works with a single shard but crashes with several. Fix it so it meets the requirements below, for any number of shards.

## Requirements
- `Scan` returns a channel at once, and scans every shard at the same time, each in its own goroutine.
- Each matching row is sent on the channel as soon as it's found; rows from one shard arrive in that shard's order.
- **The channel is closed once every shard has been scanned, and not before**, so the caller can `range` over it and gets every match.
- With no shards, or no matches, the channel is simply closed and empty.
- It works for any number of shards, from none to dozens.
