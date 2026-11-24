The four widgets call `balance` at the same moment. Whichever lookup takes the mutex first finds no call for `member-8812`, puts one in the map and calls `fetchPoints`. The other three find that call in the map and wait on its `done`. Which widget gets there first is up to the scheduler and changes from run to run, but it makes no difference to the result: the one that calls `fetchPoints` and the ones that wait all return the same `points` and `err`.

The first request times out at 300ms. The group deletes the call from the map and closes `done`, and all four widgets get `loyalty backend: timeout`, including the three whose lookups never called the backend themselves. That's what sharing a call means: its error is shared exactly like its value.

Each widget then sleeps 100ms and tries again, so all four retry at 400ms. The failed call is no longer in the map (it was deleted when it finished), so the first retry to arrive starts a new request and the other three join it. It succeeds at 700ms, and every widget gets 1250 points. So it prints:

```
header: 1250 points after 2 tries
basket: 1250 points after 2 tries
rewards banner: 1250 points after 2 tries
checkout: 1250 points after 2 tries
backend calls: 2
```

Two requests reach the backend for eight lookups: one per round of lookups that overlap. That's the point for a struggling backend: four widgets retrying together don't become four retries. It also shows the limit: the group dedupes only calls that overlap in time. Had the widgets retried at different moments, more than 300ms apart, each retry would have been a request of its own.

And it's why the error doesn't stick. A single-flight group isn't a cache: a finished call is removed before anyone else can find it, so the next lookup asks the backend again. The timeout reaches only the lookups that were waiting for that request.

`backendCalls` is safe without a lock here because only the shared call touches it, and the group's mutex and `done` order one call after the next.

## Answer
It prints `header`, `basket`, `rewards banner` and `checkout`, each with `1250 points after 2 tries`, then `backend calls: 2`.

- The four first lookups overlap, so one of them (whichever reaches the group first; it varies) makes the request and the other three wait for it. The four retries, all at 400ms, overlap too and share a second request.
- The first request's timeout goes to all four widgets, not just the one whose lookup made it: the waiters get the shared call's error as well as its value.
- The call is deleted from the map when it finishes, so the retries don't find it: the group shares only calls in flight and caches nothing, so the next lookup makes a fresh request.

## Rubric
1. It prints all four widgets with 1250 points after 2 tries and `backend calls: 2`.
2. Concurrent lookups share one request: one lookup (whichever gets there first) calls the backend and the rest wait for it, so each round of overlapping lookups is one request, the first round and the retries at 400ms.
3. The first request's error goes to all four widgets, including those that didn't make the request; the finished call is removed from the map, so the retries make a new request rather than getting the old error.
