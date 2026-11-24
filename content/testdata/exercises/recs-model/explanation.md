Three failures open the breaker. After the 50ms cool-down, eight page views call at once. Each one sends an `allow` request, and the owner goroutine answers each on its own: it's open, the cool-down is over, so yes. Nothing about that answer changes the owner's state, which only changes when a `report` arrives, and the first report comes 100ms later, when the first call to the slow, just-restarted model returns. By then all eight have been let through. It prints `calls to the model while it warmed up: 8`.

An owner goroutine makes each *message* atomic: it handles one request at a time, so its state is never read and written at once, and there's no data race. It doesn't make a *sequence* of messages atomic. Here a caller's check (`allow`) and the act it's based on (calling the model, then `report`) are separate messages, and other callers' messages are handled in between. It's the same check-then-act race as with a mutex released between the check and the act. Moving the state into a goroutine moved the race; it didn't remove it.

The fix is to make the answer to `allow` also be the claim. When the owner says yes to a trial, it moves to half-open in that same step, and refuses every other `allow` until the trial's report arrives:

```go
case reply := <-b.allow:
	switch {
	case st == closed:
		reply <- verdict{ok: true}
	case st == open && time.Since(openedAt) >= b.coolDown:
		st = halfOpen
		reply <- verdict{ok: true, trial: true}
	default:
		reply <- verdict{}
	}
```

The reply tells the caller whether it's the trial, and the caller sends that back with its report, so the owner knows which report ends the trial: a trial's success closes the breaker and its failure reopens it with a fresh cool-down, while a report from a call that started while closed is ignored once the state has moved on. (In the subject, every success closes the breaker, and every failure while open restarts the cool-down, whatever call it came from.)

## Answer
It prints `calls to the model while it warmed up: 8`.

- After the cool-down, each of the eight callers sends `allow`; the owner answers yes to each, because it's open with the cool-down over, and its state only changes when a report arrives, 100ms later.
- An owner goroutine makes each message atomic, not a sequence: a caller's `allow` and its later `report` are separate messages with other callers' messages in between. That's a check-then-act race without any data race.
- Fix: when the owner lets the trial through, it moves to half-open in the same step and refuses every other `allow` until the trial reports; the reply says whether the call is the trial, and the caller passes that back with its report so only the trial's report closes or reopens the breaker.

## Rubric
1. It prints 8: every caller's `allow` after the cool-down is answered yes, because the owner's state only changes when the first report arrives, after the slow call returns.
2. The owner goroutine serialises messages, not a caller's sequence of `allow` then `report`; other callers' `allow`s are handled in between, so it's a check-then-act race with no data race.
3. Fix: the owner moves to half-open when it grants the trial, in the same step as the check, and refuses the rest until the trial reports.
4. The caller must know, and report back, whether it was the trial, so that only the trial's result closes or reopens the breaker and results from calls that started while closed don't.
