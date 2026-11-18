## What it should do
`Enqueue` turns a slice of jobs into a channel that callers receive jobs from.

- **When `Enqueue` returns, the channel already holds every job, in order, and is closed.**
- With no jobs (including a `nil` slice), the channel is empty and closed.
- Callers may receive every job, some of them, or none at all; no receive blocks.
- Nothing `Enqueue` started is still running when it returns, however many jobs the caller reads.

## What goes wrong
Any call to `Enqueue` with at least one job never returns.

## Your task
Fix `Enqueue` so it returns, and does everything described above.
