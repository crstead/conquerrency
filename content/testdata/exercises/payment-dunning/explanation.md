Code whose behaviour is "something happens 72 hours later" can't be tested on the real clock. Waiting three days is out, so real-time tests either shrink the delay (impossible here: it's a constant, and shrinking it tests a different program) or don't check the timing at all, which is how the 72-minute bug got through.

Inside a `synctest` bubble the `time` package runs on a fake clock. `time.Sleep(30 * 24 * time.Hour)` returns at once in real time, but on the way the clock jumps from one pending timer to the next, and each timer fires at exactly its time. So the test can do what a real-time test can't: let a month pass and see when each reminder was sent, **to the nanosecond**.

```go
start := time.Now()
r := newDunning(func(invoice string) {
	mu.Lock(); defer mu.Unlock()
	sent[invoice] = append(sent[invoice], time.Since(start))
})
defer r.Stop()

r.ChargeFailed("INV-1")  // never paid
r.ChargeFailed("INV-2")  // paid after an hour
time.Sleep(time.Hour)
r.Paid("INV-2")
time.Sleep(30 * 24 * time.Hour)
synctest.Wait()

// INV-1: exactly []time.Duration{ReminderAfter}; INV-2: nothing
```

Recording the time of every email and comparing with an exact list catches all of it at once: too early, too late, the wrong unit, a second reminder, a reminder never sent. A paid invoice tested alongside shows that `Paid` cancels.

Points that make this deterministic:

- Compare exactly. A tolerance ("within an hour of 72h") is what a real-time test needs to absorb scheduling delays; on the fake clock there are none, and a tolerance only lets wrong timings through.
- The `email` callback runs in the timer's goroutine, so what it records needs a mutex; `-race` would report an unguarded map. `synctest.Wait` at the end also makes sure any callback that fires as the long sleep ends has finished.
- `defer r.Stop()` so no timers are left scheduled.

## Rubric
1. In a `synctest` bubble time runs on a fake clock: sleeping for days takes no real time, and timers fire exactly on time, so the test can let the 72 hours (and long after) pass for real in the code.
2. Record when each reminder is sent (`time.Since` a start time, under a mutex, since the callback runs on another goroutine) and compare with the exact expected list: one reminder at exactly `ReminderAfter`, none for a paid invoice; sleep well past 72h to see a second or late reminder.
3. Compare exactly, not within a tolerance: on the fake clock there is no scheduling delay to allow for, and a tolerance lets early or late reminders through.
