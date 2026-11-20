An order service consumes a message queue. `Receive` leases a message: the consumer must finish handling it before the lease runs out, or the queue hands it to another consumer and the order is processed twice. `Drain` empties the queue with at most `workers` messages being handled at a time.

## Your task
Users report that when the queue is long, most leases run out before their messages are handled, so orders get processed twice. Fix `Drain` so it meets the requirements below.

## Requirements
- Every message is handled exactly once. `workers` is at least 1.
- **At no moment are more than `workers` messages leased and not yet handled**: a message counts from the moment `Receive` returns it until its `handle` call returns.
- While messages are waiting in the queue, `workers` messages are being handled: 10 one-second messages with 3 workers take 4 seconds.
- `Drain` returns once every message has been handled, leaving nothing running; with an empty queue it returns at once.
