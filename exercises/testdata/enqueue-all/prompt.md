`Enqueue` turns a slice of jobs into a channel that callers receive jobs from.

## Your task
Users report that `Enqueue` never returns once it has any jobs. Fix it so it returns and meets the requirements below.

## Requirements
- **When `Enqueue` returns, the channel already holds every job, in order, and is closed.**
- With no jobs (including a `nil` slice), the channel is empty and closed.
- Callers may receive every job, some of them, or none at all; no receive blocks.
- Nothing `Enqueue` started is still running when it returns, however many jobs the caller reads.
