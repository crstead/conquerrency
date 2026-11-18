## What it should do
A table is split into shards. `Scan` scans every shard at the same time and sends each matching row on one channel **as soon as it's found**. The channel is closed once every shard has been scanned, so callers can `range` over it.

## What goes wrong
With a single shard `Scan` works, but with several it crashes.

## Your task
Fix `Scan` so it does everything its comment promises, for any number of shards.
