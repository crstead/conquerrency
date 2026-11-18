## What it should do
`Enqueue` hands its caller a channel that **already holds every job**, in order, and is closed. Callers then receive as many jobs as they like, or none at all, without blocking and without leaving anything running.

## What goes wrong
Any call to `Enqueue` with at least one job never returns.

## Your task
Fix `Enqueue` so it returns, and does everything described above.
