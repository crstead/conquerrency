Write a `Broker[T]` that broadcasts each published value to every current subscriber. `New` returns an empty one.

- `Subscribe(buf)` returns a new channel with a buffer of `buf` values, plus an `unsubscribe` function. Each subscriber receives every value published while it's subscribed, in the order published.
- `Publish(v)` never blocks: if a subscriber's buffer is full, that subscriber misses `v`; the others still get it.
- `unsubscribe` stops deliveries to that subscriber and closes its channel, so a `range` over it ends. Calling it more than once is harmless.
- `Subscribe`, `Publish` and `unsubscribe` are called from many goroutines at once.
