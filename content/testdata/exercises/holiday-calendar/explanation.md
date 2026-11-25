`sync.Once` runs its function exactly once, whatever happens in it. The four workers all call `Do` at once. One of them runs the fetch, and the other three wait inside `Do` until it has returned. The API is down for that one call, so the function stores the error and returns, and all four workers see `c.err` and fail.

That one call is final. `Once` counts the function as done as soon as it returns, and it has no idea that this run "failed". Every later `IsHoliday` skips the fetch and returns the cached error. That's true even though the API would answer now. So it prints:

```
workers that failed: 4 of 4
2026-12-25 holiday: false, error: calendar api: 503 Service Unavailable
2026-12-28 holiday: false, error: calendar api: 503 Service Unavailable
calendar API calls: 1
```

The payroll run would now treat Christmas as a working day until the service restarts. Caching the error is the right behaviour for a failure that won't fix itself, such as a malformed config file. For a transient one, like a network blip or a 503, it turns a moment's outage into a permanent one.

`sync.OnceValues(fetch)` doesn't change that. It caches the `(value, error)` pair just as this code does, so a failed first call stays failed.

To retry failures, keep your own "loaded" state and set it only on success. Hold a mutex from the check through the fetch, so concurrent callers still share one fetch rather than all hitting the API:

```go
func (c *Calendar) IsHoliday(date string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.loaded {
		list, err := c.fetch()
		if err != nil {
			return false, err // not loaded: the next call tries again
		}
		c.days = toSet(list)
		c.loaded = true
	}
	return c.days[date], nil
}
```

The callers that were waiting for a fetch that failed then try again one at a time. If that's too many tries while the API is down, add a short back-off, or keep the time of the last failure and return its error until a little time has passed.

Resetting the `Once` after a failure (`c.once = sync.Once{}`) isn't a fix. It writes the `Once` while other goroutines may be inside `Do` on it, which is a data race.

## Answer
It prints `workers that failed: 4 of 4`, then `false` with the 503 error for both dates, then `calendar API calls: 1`.

- One worker runs the fetch inside `once.Do`; the others wait in `Do` until it returns, then all see the stored error.
- `Once` counts the function as done when it returns, error or not, so it never runs again: every later call returns the cached error, and the API is called only once.
- `sync.OnceValues` caches the error with the value, so it wouldn't retry either.
- Fix: a mutex held across the check and the fetch, with a `loaded` flag set only when the fetch succeeds, so a failure leaves it unset and the next call fetches again, while concurrent callers still wait for one fetch.

## Rubric
1. It prints 4 of 4 workers failed, both later lookups return `false` with the 503 error, and 1 API call: one worker runs the fetch inside `Do` and the others wait for it and get its error.
2. `Once` marks its function done when it returns, whether or not it failed, so the error is cached and the fetch never runs again; `sync.OnceValues` caches the error the same way.
3. To retry failures: guard the fetch with a mutex held across the check and the fetch, and set a "loaded" flag only on success, so concurrent callers still share one fetch and a failure is retried by the next call.
