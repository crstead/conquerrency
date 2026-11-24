A booking platform tells a partner hotel chain about new and changed bookings by posting webhooks to the partner's endpoint. `DeliverAll` delivers a backlog of events with a pool of workers, and posts an event again if the partner's endpoint fails. The partner allows at most `perSecond` requests in any second and suspends the integration if there are more.

## Your task
On a normal day `DeliverAll` keeps to the partner's limit, but the partner suspended the integration yesterday while their endpoint was failing: it went well over the limit then, as the example test shows. Fix it so it meets the requirements below.

## Requirements
- Every event is delivered by a pool of `workers` goroutines. A post that fails is tried again after `retryAfter`, up to `tries` posts per event; after that `DeliverAll` returns an error that wraps the last failure.
- **At most `perSecond` requests reach the partner in any span of one second**, counted from when each post starts, whether the posts succeed or fail.
- Events go out as fast as that allows: with a limit of 5 and no failures, 10 events are posted five at 0s and five at 1s.
- Once `ctx` is done, `DeliverAll` returns straight away with an error that `errors.Is` `ctx.Err()`, and nothing more is posted.
