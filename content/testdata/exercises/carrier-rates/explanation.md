Each step of `quote` is under the lock, but the decision isn't acted on in the same critical section. Once the cool-down has passed, the check `g.open && time.Since(g.openedAt) >= coolDown` is true for every caller, and it stays true until the trial *ends*, because nothing changes the state when the trial *starts*. So every checkout that arrives while the trial is waiting on the carrier also concludes "the cool-down is over, this is the trial" and calls the carrier. A carrier coming back from an outage gets the full checkout traffic at once, which is exactly what the half-open state is there to prevent.

That's a check-then-act race even though there's no data race: `-race` is silent, because every access is locked. What's missing is that the check and the act ("I'm the trial, everyone else stay out") happen together.

The fix is a real half-open state, set in the same critical section as the check:

```go
case open:
	if time.Since(g.openedAt) < coolDown {
		g.mu.Unlock()
		return 0, errOpen
	}
	g.state = halfOpen // claim the trial
	trial = true
case halfOpen:
	g.mu.Unlock()
	return 0, errOpen
```

The first caller to see the cool-down over moves the breaker to half-open before unlocking, so every caller after it sees half-open and is refused. The caller remembers in a local that it's the trial, and records the outcome under the lock afterwards: success closes the breaker with the count at 0, failure opens it again from now.

The same local-variable idea handles quotes that were already in flight when the breaker opened: a quote that wasn't the trial and finds the state no longer closed has nothing to say about the carrier's current state, so it changes nothing. In the starter, such a late failure counts as a fourth failure and restarts the cool-down.

The carrier is still called without the lock. Holding `g.mu` across `g.Quote` would also stop the stampede, but quotes to a healthy carrier would then take turns, and during a trial the other checkouts would queue on the mutex for the whole trial instead of being refused at once.

## Rubric
1. Nothing marks the trial as started, so every caller that checks after the cool-down and before the trial ends also decides it's the trial and calls the carrier; each step is locked, so it's a check-then-act race, not a data race.
2. The decision and the claim must happen in one critical section: the caller that sees the cool-down over sets the state to half-open before unlocking, and callers that see half-open are refused.
3. The outcome is recorded under the lock afterwards, using what the caller remembered (trial or not): a trial's success closes with the count at 0, its failure reopens with a fresh cool-down, and a quote that started closed changes nothing once the state has moved on.
4. The carrier is called without the lock held, so quotes to a closed breaker run concurrently and refusals don't wait for a slow trial.
