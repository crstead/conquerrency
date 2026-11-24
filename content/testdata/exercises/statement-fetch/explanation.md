The limiter is correct: the scheduler gets 5 tokens a second. But the token is taken when a customer is put on the *queue*, and the bank counts *calls*. Between the two is a buffer of 50 and four workers that call as fast as they can, so the limiter only limits the calls while the workers keep up with the queue.

At 0s the four workers take the first four customers and call the bank, which is down, so all four calls hang until 10s. The scheduler carries on at 5 a second, and by 10s the queue holds its full 50. When the bank comes back, the four calls finish at 10.1s and the workers drain the backlog at their own speed, four calls every 100ms: 40 calls between 10.1s and 11.1s, eight times the limit. It prints `busiest second: 40 calls` and `all fetched after 19.2s` (the scheduler takes its last token at 19s). On a night when the bank is up the whole time, the workers keep up and there are never more than 5 calls a second, so testing on a normal night shows nothing.

The tokens were all spent at the right rate; they were just spent long before the calls they paid for. Any buffer between the limiter and the call, a channel, a queue, a retry backlog, can save up spent tokens and release them all at once.

Making the queue unbuffered shrinks the burst, but doesn't remove it. The scheduler takes a token, then blocks handing the customer over while the workers hang. When the workers free up, that customer goes out on a token from ten seconds ago, and five fresh tokens are taken at once: 6 calls in the next second. Any gap between taking the token and making the call can be stretched by a stall.

The fix is to take the token immediately before the call, in the worker:

```go
for c := range queue {
	lim.wait()
	b.statement(c)
}
```

with the scheduler only queueing customers. The four workers then share the one limiter, and every call has a fresh token, whatever happened before it. The queue can stay as big as you like; it now holds work, not spent tokens.

## Answer
It prints `busiest second: 40 calls` and `all fetched after 19.2s`: the app goes eight times over the bank's limit.

- The scheduler takes a token per customer as it *queues* them, not when the call is made. While the bank is down, the four workers hang in their calls and the scheduler fills the queue, 5 a second, up to its 50.
- When the bank comes back at 10s, the workers drain the queue as fast as they can, four calls every 100ms: 40 calls in a second, all paid for with tokens taken seconds earlier.
- An unbuffered queue doesn't fix it: the scheduler still takes a token and then waits to hand over the customer, so after a stall one stale-token call plus five fresh ones go out together (6 in a second). Any gap between taking the token and calling can be stretched.
- Fix: take the token in the worker, immediately before each call, with one limiter shared by all workers; the queue then holds only work.

## Rubric
1. It prints `busiest second: 40 calls` (and `all fetched after 19.2s`), well over the limit of 5.
2. The tokens are taken when customers are queued, not when the bank is called: while the workers hang, the queue fills at the allowed rate, and when the bank comes back the workers drain it as fast as they can, spending tokens taken long before.
3. An unbuffered queue makes the burst smaller but not gone: a token can still be taken and then held while the scheduler waits to hand the customer over (6 calls in a second).
4. Fix: wait for the limiter right before each call, in the workers, sharing one limiter, so nothing can stand between the token and the call it allows.
