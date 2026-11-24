`Score` claims the trial correctly, and it even ignores a closed-state score that ends after the breaker has moved on. What it gets wrong is how it decides that a result is still relevant. A trial assumes the breaker is still half-open when it ends: `case trial:` closes it regardless. If an operator forces the breaker open while the trial is in flight, the trial's success overwrites `forcedOpen` with `closed`, which is the symptom. A failing trial would likewise turn `forcedOpen` into an ordinary `open` that ends after a minute.

Checking the state value at the end doesn't fix it either. Comparing `s.state` with what it was at the start (`halfOpen` for a trial, `closed` otherwise) misses changes that come back to the same value. Five scores start while closed; an operator forces the breaker open and then resets it; the five then fail. The state is `closed` again, so the check passes and the failures count, opening a breaker that was just reset, on evidence from before the reset. It's the ABA problem: the state is the same value but not the same breaker period.

What a score needs to know is "has anything changed the breaker since I started?" A generation counter answers that. Every change of state (opening, half-opening, closing, `ForceOpen`, `Reset`) bumps `s.gen` under the lock. A score reads `gen` in the same critical section where it decides to go ahead, and when it ends, under the lock again, applies its result only if `s.gen` still has that value:

```go
gen := s.gen // read while deciding
s.mu.Unlock()
risk, err := s.score(p)
s.mu.Lock()
switch {
case s.gen != gen:
	// the breaker changed while this score was in flight: ignore it
case trial && err != nil:
	...
```

Counting failures doesn't bump the generation: scores that run side by side in the same closed period all count.

The lock is still released while the service is called, so scores run at the same time and the console never waits for a slow one.

## Rubric
1. A trial in flight when the operator forces the breaker open ends by setting the state to closed (or to an ordinary open), overwriting the forced open: the result is applied to a state that has changed since the score started.
2. Checking that the state still has the value it had at the start isn't enough: after `ForceOpen` and `Reset` it's closed again, and scores from before the reset would still count (the ABA problem).
3. Fix: a generation counter bumped on every state change under the lock; a score reads it when it decides to go ahead and applies its result only if it's unchanged when it ends.
4. The service is still called without the lock, so scores run concurrently and refusals and the console don't wait.
