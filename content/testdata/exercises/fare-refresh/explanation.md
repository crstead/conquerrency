There are two retry loops, and one runs inside the other: each of `refresh`'s 4 tries is a call to `client.fares`, which itself makes up to 3 calls. Tries multiply across layers, so a route that keeps failing costs the API 4 × 3 = 12 calls. With a third layer of 3 (a job runner that re-runs failed jobs, a load balancer that retries 503s) it would be 36, and every layer added multiplies again.

The timing, on the fake clock: a failing `client.fares` takes 50ms, waits 100ms, 50ms, waits 200ms, 50ms: 450ms for 3 calls. `refresh` adds waits of 1s, 2s and 4s between four of those, so a route gives up after 4 × 450ms + 7s = 8.8s and 12 calls. The first ten routes, one per worker, do exactly that: 120 calls, and all ten are left stale at 8.8s, a little before the API comes back. The next ten start at 8.8s, make 3 calls each before the API is up (30 more) and succeed at 10.3s, and the last 40 go straight through. It prints:

```
calls while the API was down: 150
most calls for one route: 12
routes left stale: 10 of 60
job done after 10.5s
```

Without the SDK's retries, each of `refresh`'s tries is a single call: a route gives up after 4 calls over 7.2s, the second ten routes make 2 calls each before the API is up, and the output is 60 calls while the API was down, at most 4 for one route, and *the same* 10 routes left stale, done after about the same time. So the SDK's retries made the API take two and a half times as many calls while it was down, and bought nothing: its three calls all fall within 450ms, far too short to ride out a deploy, and they don't change when `refresh` gives up. All they do is turn each of `refresh`'s carefully backed-off tries into a burst of three, on an API that's trying to come back up. On a real outage with thousands of clients, that's what keeps a recovering service down.

The rule is to retry at one layer, the one that knows enough to decide: here `refresh`, which knows the job runs again in a few minutes and what a stale fare costs. The SDK's quick retries are worth something only for the failures they're meant for (a dropped connection, a single 502 from one server); the usual way to get both is for the lower layer not to retry at all (or once at most, only for connection errors) and to say what kind of failure it was, so the top layer decides. For an outage, `refresh`'s schedule is what matters: 10 routes went stale because it gives up after 8.8s; a time budget (for example a ctx deadline that covers the job's whole run) and jitter between workers serve it better than a count of tries. And when every worker is failing at once, the job can stop calling for a while (a circuit breaker) instead of each worker spending its retries on an API that's plainly down.

## Answer
It prints `calls while the API was down: 150`, `most calls for one route: 12`, `routes left stale: 10 of 60` and `job done after 10.5s`.

- The SDK's retry loop runs inside each of `refresh`'s tries, so the tries multiply: a route that keeps failing gets 4 × 3 = 12 calls, over 8.8s (each failing `client.fares` takes 450ms, plus `refresh`'s waits of 1s, 2s and 4s). The first ten routes are left stale at 8.8s, just before the API is back.
- Without the SDK's retries the API would get only 60 calls while down (4 at most for one route), and still 10 routes would be left stale at about the same time: the SDK's retries add load (two and a half times the calls) and no resilience, since all three fall within 450ms, far too short for an outage, and each backed-off try becomes a burst.
- Retries multiply with every layer that retries (a third layer of 3 would make it 36 calls per route).
- Fix: retry at only one layer, the one that knows the context (`refresh`); the SDK shouldn't retry (or at most once, for connection errors) and should report the kind of failure. Give `refresh` a time budget long enough for the outages to ride out, with jitter, rather than a count of tries.

## Rubric
1. It prints 150 calls while the API was down, 12 calls at most for one route, 10 of 60 routes left stale and the job done after 10.5s.
2. The SDK's retries run inside each of `refresh`'s tries, so the tries multiply: 4 × 3 = 12 calls for a route that gives up, over 8.8s; every layer that retries multiplies the load again.
3. Without the SDK's retries the API gets 60 calls while down instead of 150, and the same 10 routes are left stale: the inner retries add load on a recovering service but no resilience, since they're over within 450ms.
4. Fix: retry at a single layer, the one that knows the context (here `refresh`), with lower layers not retrying (or only connection errors, once); `refresh`'s schedule should be a time budget suited to outages, with jitter.
