## What it should do
`ForEach` calls `work` once for every item, running **up to `limit` calls at the same time** (never more), and returns once every call has finished.

## What goes wrong
Any call to `ForEach` with at least one item never returns.

## Your task
Fix `ForEach` so that:
- it returns
- it never has more than `limit` calls running at once
- it still runs `limit` calls side by side when there is enough work
