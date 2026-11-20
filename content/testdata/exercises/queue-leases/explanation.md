The semaphore in the starter does limit something: at most `workers` calls to `handle` run at once. But it's acquired inside the goroutine, after the message has already been received. The loop itself never waits: it calls `Receive` as fast as it can and starts a goroutine for each message, so the whole queue is leased within moments, and most of those goroutines sit blocked on `sem <- struct{}{}`, holding a lease that's running out.

A limit has to sit in front of the thing being limited. Here that's the lease, so nothing may call `Receive` unless a worker is free to handle the message straight away. Two shapes do that:

- A fixed pool of `workers` goroutines, each looping `Receive` then `handle` until the queue is empty (`Receive` is safe for concurrent use). A worker only asks for a message when it's free.
- Keep the loop, but acquire the semaphore **before** `Receive`, and release it when `handle` returns (and straight away if `Receive` reports the queue empty).

Either way at most `workers` messages are leased, each one is being handled, and whenever messages wait, all `workers` are busy. The fixed pool also starts only `workers` goroutines instead of one per message.

Tempting fixes that fail:

- Acquiring the semaphore in the loop, but after `Receive`. Goroutines are now bounded, but while every slot is busy the loop holds one more leased message, waiting for a slot: `workers + 1` leases.
- A fixed pool fed by a loop that receives and sends each message on a `jobs` channel. Same flaw: the loop leases the next message and then waits, holding it, until a worker takes it. A buffered `jobs` channel makes it worse, adding a lease per slot.

## Rubric
1. The starter's semaphore limits the `handle` calls, not the leases: the loop calls `Receive` without waiting, so it leases the whole queue at once and the waiting goroutines' leases run out.
2. Nothing may call `Receive` unless it can handle the message straight away: a fixed pool of `workers` goroutines each looping `Receive` then `handle`, or acquiring the semaphore before `Receive` and releasing it after `handle`.
3. Waiting for a free worker after `Receive` (a semaphore taken after receiving, or a loop feeding a `jobs` channel) still holds one extra lease, or more with a buffer, so more than `workers` messages are leased.
