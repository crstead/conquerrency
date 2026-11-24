`limiter` is a buffered channel of 10 slots: `acquire` fills a slot and `release` empties one when the call has returned. That is a semaphore. It limits how many calls are *in progress at once*, not how many are *made per second*.

All 100 goroutines start together. Ten get a slot and call the vault; the other 90 block in `acquire`. 20ms later the first ten return and release their slots, and the next ten go in, and so on. So there are never more than ten calls at once (`most at once: 10`), but ten every 20ms is 500 a second, and all 100 calls are made within 200ms: `busiest second: 100 calls`, ten times what the vault allows. The vault would refuse 90 of them.

A semaphore of size `n` keeps to "n per second" only if every call takes at least a second: then a slot can't be reused within the second. The faster the vault answers, the further over the limit it goes, which is exactly backwards: a vault that's answering quickly is a vault that's healthy, and it still refuses the calls.

A rate limit has to be measured in time: a slot is given back a fixed time after it was taken, whether or not the call has finished. With the same channel, give the slot back a second after the call starts:

```go
func (l limiter) acquire() {
	l <- struct{}{}
	time.AfterFunc(time.Second, func() { <-l })
}
```

and drop the `release`. Now at most 10 calls start in any second however long they take; 100 cards take 9 seconds. (`golang.org/x/time/rate` is the standard token bucket for this.) If the vault also limits how many calls may be *open* at once, that's a second, separate limit, and keeping the semaphore as well is right.

## Answer
It prints `most at once: 10` and `busiest second: 100 calls`.

- `limiter` is a semaphore: a slot is taken in `acquire` and given back in `release` as soon as the call returns, so it limits calls in progress at once to 10, not calls per second.
- Each call takes 20ms, so ten calls go in every 20ms and all 100 are made within 200ms; the vault sees 100 calls in a second, ten times its limit.
- It would only keep to 10 a second if every call took at least a second; the faster the vault answers, the further over the limit it goes.
- Fix: give each slot back a fixed second after it was taken (for example `time.AfterFunc(time.Second, ...)` in `acquire`, with no `release`), or use a real rate limiter such as `golang.org/x/time/rate`.

## Rubric
1. It prints `most at once: 10` and `busiest second: 100 calls`: all 100 calls are made within about 200ms.
2. `limiter` is a semaphore: it caps how many calls are in progress at once, and a slot is given back as soon as a call returns, so with 20ms calls the slots are reused 50 times a second.
3. It keeps to 10 per second only if every call takes at least a second; how many calls are made per second depends on how fast the vault answers.
4. Fix: a slot (token) must come back a fixed time after it was taken, not when the call ends (for example `time.AfterFunc(time.Second, ...)` putting it back), or use a proper rate limiter.
