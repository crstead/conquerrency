`Get` handles every way to win: the nearest replica answering in time, a backup asked after `HedgeAfter`, a backup asked early because a replica failed. It doesn't handle losing. A failed replica's error is appended to `errs` and the next replica is asked, but when there is no next replica nothing happens: the loop goes back to its `select` and waits.

Once every replica has failed, nothing can ever arrive on `results`, the hedge timer has fired for the last time (or will, and finds nobody to ask), and the only way out left is `ctx.Done()`. With every region down, each photo request sat there until the load balancer gave up on it and the request's context was cancelled, 60 seconds later. Meanwhile each one held a server goroutine, and with every page asking for dozens of photos, the site ran out of room for anything else. In a test without a deadline, `synctest` reports it as a deadlock straight away.

A first-response race has to have a last-response rule too: when every source has failed, there's nothing left to wait for, and the caller should hear so now. Count the failures, and give up when there's one per replica:

```go
errs = append(errs, r.err)
if len(errs) == len(s.Replicas) {
	return nil, fmt.Errorf("photo %s: every replica failed: %w", key, errors.Join(errs...))
}
```

That's the only point where it's certain: every replica has been asked (each failure asks the next at once, and only `len(s.Replicas)` can fail), and each has answered. `errors.Join` keeps every region's reason, which is what the on-call engineer needs: "eu refused, de returned 500, us reset" says the whole bucket is down, not one region. The page then shows its placeholder.

Tempting fixes that fail:

- Giving up when nothing is in flight, i.e. when `len(errs) == next`. It's checked before the next replica is asked, so a nearest replica that fails fast ends the request, though the other two were never asked. One fast failure must not decide the answer.
- Returning only the last error. It's a real error, but it names one region and drops the others' reasons.
- Making `results` unbuffered. The replicas that lose block for ever on their send once `Get` has returned. The buffer of `len(s.Replicas)` is what lets them finish.

## Rubric
1. When every replica has failed, the loop keeps waiting in `select`: nothing will arrive on `results`, the hedge has no one left to ask, and only the caller's `ctx` (the load balancer's timeout, 60s later) ends it; with no deadline it hangs for ever.
2. The fix counts failures and returns as soon as there's one per replica, with an error wrapping every replica's error (e.g. `errors.Join`).
3. Giving up when nothing is in flight would let the nearest replica's fast failure decide before the others are asked; the buffered `results` must stay, so the losers can send and finish after `Get` returns.
