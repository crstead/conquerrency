While the shop is quiet, nobody takes tokens, but the ticker keeps adding them, one every 100ms, until the channel is full at 10 (after that the refill's `default` throws them away). So after the quiet spell the bucket holds 10 tokens.

When the 30 shoppers start typing, ten of them take those ten tokens at once and call the API straight away. The other twenty wait for the refill, which goes on adding a token every 100ms; the shoppers started 50ms after a tick, so the calls go out at 0.05s, 0.15s, and so on up to 1.95s. In the second from 0s to 1s that is the 10 saved-up calls plus 10 refilled ones at 0.05s to 0.95s: `busiest second: 20 calls`, twice the limit. The last call goes out at 1.95s: `all 30 done after 1.95s`.

The refill rate is right, ten a second, but a bucket's capacity is a *burst allowance on top of* the rate: in any span of time `t` it lets through up to `capacity + rate × t`. With a capacity of 10 that's up to 20 in a second. If the shop had been busy just before, the bucket would be empty, and the calls would be spaced 100ms apart, ten a second; the limit is broken only after a quiet spell, which is why it's easy to miss in a load test that starts the clock already busy.

To allow a burst after a quiet spell but never more than 10 in any second, measure the second from each call: keep 10 tokens, and give each one back a second after it was *taken*, instead of refilling on a schedule:

```go
func (b *bucket) wait(ctx context.Context) error {
	select {
	case <-b.tokens:
		time.AfterFunc(time.Second, func() { b.tokens <- struct{}{} })
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

with the bucket filled at the start and no refill goroutine. Then the first ten calls after a quiet spell go straight away, and the next ten wait until a second after them. (Keeping the ticker but with a capacity of 1 also stays close to the limit, but then a burst after a quiet spell is spread over a second instead of going at once.)

## Answer
It prints `busiest second: 20 calls` and `all 30 done after 1.95s`: the shop goes twice over the API's limit.

- During the quiet spell the refill fills the bucket to its capacity of 10 (and then drops the extra tokens).
- When the burst comes, ten calls take the saved tokens at once, and the refill goes on adding one every 100ms, so ten more go out within the same second: 20.
- A bucket lets through its capacity on top of its rate; if the shop had been busy, the bucket would have been empty and the calls spaced 100ms apart, ten a second.
- Fix: count the second from each call, by giving each of 10 tokens back a second after it was taken (for example with `time.AfterFunc`) instead of refilling on a ticker; the first ten after a quiet spell still go at once.

## Rubric
1. It prints `busiest second: 20 calls` (and `all 30 done after 1.95s`), so the shop goes over the limit of 10.
2. While the shop is quiet the refill fills the bucket to 10 tokens; when the burst comes, those ten go at once and the refill lets ten more through in the same second.
3. A token bucket allows its capacity on top of its refill rate; it happens only after a quiet spell: with an empty bucket the calls are spaced 100ms apart, ten a second.
4. Fix: count the window from each call, giving each token back a second after it was taken (a sliding window), not refilling on a schedule into a bucket that holds a full second's worth.
