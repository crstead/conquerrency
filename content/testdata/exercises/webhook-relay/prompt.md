A SaaS app tells its customers' systems about invoices and sign-ups through webhooks. A `Relay` queues each event and delivers it with a fixed pool of `workers` goroutines. On every deploy the old process calls `Shutdown` and exits as soon as it returns.

## Your task
After each deploy, a few events that `Submit` accepted are never delivered: the process exits while they are still queued or being delivered. Fix `Relay` so it meets the requirements below.

## Requirements
- `Submit` never blocks: it queues the event and returns nil, or returns `ErrFull` when the queue is full, or `ErrClosed` once `Shutdown` has been called.
- Events are delivered by the `workers` goroutines, never more than `workers` at a time.
- **When `Shutdown` returns, every event `Submit` accepted has been delivered**, including those still in the queue when it was called, and the workers have exited.
- `Shutdown` may be called more than once, also at the same time from different goroutines; every call returns only once the relay has finished. On an idle relay it returns at once.
