A travel site's API gateway forwards requests to partner APIs (payments, shipping, tracking and dozens more), each behind its own circuit breaker. Each partner's breaker settings are kept in a config service, which is slow and rate-limited, so the gateway creates a partner's breaker the first time a request for it comes in.

## Your task
There is a bug in `Gateway`. Fix it so it meets the requirements below.

## Requirements
- `Do` and `State` are called from many goroutines at once. Requests to an upstream run at the same time while its breaker is closed.
- **Each upstream has one breaker, and every request to it counts towards that breaker.** Its settings are loaded from the config service once, the first time a request for it comes in; requests to it that arrive while they're loading wait for them.
- Loading one upstream's settings never holds up requests to other upstreams, or `State`.
- After `Threshold` failures in a row, an upstream's breaker opens and `Do` returns `ErrOpen` without calling `f` for `CoolDown`; then exactly one request goes through as a trial. Its success closes the breaker; its failure opens it again for another `CoolDown`. A request that started while the breaker was closed changes nothing if the breaker has moved on by the time it ends.
- `State` reports `"closed"`, `"open"` or `"half-open"`; an upstream that hasn't been used is `"closed"`.
