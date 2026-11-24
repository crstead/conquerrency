The fake clock gives a test exact times: book now for a meeting an hour away, and the hold ends at exactly 1h10m. A real-time test can't use exact times; it waits "a bit longer" and so can't see what happens right at the boundary, and a shortened hold isn't the hold the app uses. On the fake clock the test can look at the two moments that matter: the last nanosecond before the hold ends, and the instant it ends.

The instant itself needs care. When the test sleeps until 1h10m, two things wake at the same fake moment: the test's goroutine, and the release timer's callback (an `AfterFunc` runs in a goroutine of its own). The fake clock says *when* things happen, not *in what order* goroutines that wake together run. Checking `Free` straight after the `Sleep` sometimes sees the room before the release has run, and the helper then reports the correct `Holds` as wrong, intermittently.

`synctest.Wait()` is the answer: it blocks until every other goroutine in the bubble is durably blocked (or done), that is until everything that can happen at this instant has happened. After it, the release has run, and it also gives a happens-before edge, so what the callback wrote is safely visible.

```go
time.Sleep(due - time.Nanosecond) // the last moment of the hold
synctest.Wait()
// all three rooms booked, none released; check in to one of them

time.Sleep(time.Nanosecond)       // the instant the hold ends
synctest.Wait()                   // let the release run first
// everest Free; CheckIn("denali") is ErrReleased

time.Sleep(24 * time.Hour)
synctest.Wait()
// released exactly everest and denali, once each, at due; fuji not Free
```

Other points:

- Book for a meeting in the future (an hour away), so a hold counted from the booking instead of the start shows up as a release far too early.
- Record when `onRelease` is called with `time.Since(start)` under a mutex and compare with exact times; a late release by a second, or a second call, then fails.
- Checking "a minute after, to be safe" is a real-time habit: it misses an implementation that is wrong only at the exact instant, such as one that works out "released" with `time.Now().After(deadline)`, which is false at the deadline itself.

## Rubric
1. In the bubble the test can check the exact boundaries: the last moment before the hold ends (nothing released, check-in accepted) and the very instant it ends, with the meeting booked in the future so the hold is seen to count from its start.
2. At the instant the hold ends, the release callback wakes at the same fake time as the test goroutine, and their order isn't fixed; `synctest.Wait()` after the `Sleep` lets it finish (and makes its writes visible) before the test checks, or the helper fails the correct `Holds` intermittently.
3. Compare exact times and counts (each `onRelease` recorded with `time.Since` under a mutex) and look again long after; checking "a little later" instead misses mistakes at the exact instant or by a second.
