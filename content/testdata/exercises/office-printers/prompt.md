An office's print service queues documents in a `Spooler`. Staff `Submit` jobs from their laptops; each printer on the floor runs a goroutine that calls `Next` for the next job, waiting while the queue is empty, and stops when `Next` reports that the spooler is closed. At night the service calls `Close` and then waits for every printer goroutine to stop before it exits.

## Your task
At closing time `Close` returns, but most of the printer goroutines never stop, so the print service hangs instead of shutting down. Fix `Spooler` so it meets the requirements below.

## Requirements
- `Next` returns the queued jobs in the order they were submitted, each to exactly one printer. While the queue is empty it waits, without using CPU.
- **Once `Close` has been called, every printer, whether waiting in `Next` or calling it later, gets the jobs still queued and then `false`.**
- `Submit` returns `ErrClosed` once `Close` has been called.
- All methods are safe to call from any number of goroutines at once.
