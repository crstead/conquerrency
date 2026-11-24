The worker waits for the limiter once per *event*, and then `deliver` posts that event up to three times. The partner counts *requests*. When every post succeeds the two are the same, which is why it works on a normal day; as soon as posts fail, each retry is a request the limiter never saw.

In the example test, five events are posted at 0s and all fail. At 1s their retries go out, and at the same moment the five tokens taken at 0s come back, so five more workers post new events: ten requests at 1s, against a limit of five. The worse the partner's endpoint is doing, the more requests it gets, which is the opposite of what a struggling endpoint needs.

The limiter has to sit right in front of the thing that is limited, the call to `post`, so every request takes a token, the first try and every retry:

```go
for try := 1; try <= tries; try++ {
	if try > 1 {
		// wait retryAfter, or return on ctx.Done()
	}
	if err := lim.wait(ctx); err != nil {
		return err
	}
	if err = post(ctx, e); err == nil {
		return nil
	}
}
```

with `lim` passed to `deliver` and the wait in the worker removed. The retry wait and the limiter wait are separate things: `retryAfter` is how long to leave the event alone, and the limiter then decides when its next request may go out, sharing the budget with every other worker's events.

Tempting fix that fails:

- Running no more workers than the limit allows per second. It changes how many events are in progress, but a worker still sends its retries without a token: at 2s, five events' third tries go out alongside five new events.

## Rubric
1. The limiter is waited on once per event, but `deliver` makes up to `tries` requests per event; retries never take a token, so when posts fail, the partner gets more than `perSecond` requests a second (on a normal day no retries happen, so it looks fine).
2. Every request must take a token: wait for the limiter inside the retry loop, just before each `post`, after the retry wait.
3. Limiting the number of workers doesn't fix it: what must be limited is requests reaching the partner, and only a token per request does that.
