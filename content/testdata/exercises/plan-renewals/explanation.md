The fake clock makes the times exact: the first charge is due at exactly 30 days, the retries at exactly 31 and 32 days, and the cancel comes straight after the third. The test checks at exactly 30, 31 and 32 days, because it sleeps `30 * day`, then `day`, then `day`. That's the problem: every check is at **the same fake instant** as the charge it's checking.

When the clock reaches 30 days, two things become ready at once: the test goroutine, whose `Sleep` is over, and the renewal timer's `AfterFunc` callback, which runs in a goroutine of its own. The fake clock fixes *when* things happen, not *in what order* goroutines that wake at the same instant run. `runtime.Gosched()` only offers the processor to other goroutines; it promises nothing about the callback having run, or finished, when it returns (with several Ps, the callback may be running in parallel at that moment). So now and then the check sees one charge too few: `at 31 days: 1 charges, want 2`, or a cancel not yet recorded at 32 days.

It's also a data race. `charges` and `cancelled` are written by the callback goroutines and read by the test goroutine with nothing ordering the two: no lock, no channel, and `Gosched` creates no happens-before edge. So `go test -race` reports `WARNING: DATA RACE` on `charges` (and `cancelled`) every run, whichever order the goroutines happen to run in, and fails the test.

The tool for "let everything due at this instant finish" is `synctest.Wait()`. It blocks until every other goroutine in the bubble is durably blocked or has exited: by then the callback has charged the card, scheduled the next retry and returned. That fixes the ordering. It doesn't fix the race on its own: Wait orders what the callbacks did *before* it ahead of the check, but nothing orders the check's read of `charges` ahead of the *next* callback's write a fake day later (sleeping, and the clock moving, create no happens-before edge). So the shared values also need a mutex (or an atomic):

```go
record := func(d time.Duration) { mu.Lock(); defer mu.Unlock(); charges = append(charges, d) }
count := func() int { mu.Lock(); defer mu.Unlock(); return len(charges) }
...
time.Sleep(30 * day)
synctest.Wait() // the renewal due now has run
if count() != 1 { ... }
```

With `synctest.Wait()` in place of each `runtime.Gosched()` and the mutex around `charges` and `cancelled`, the test does the same thing every time: one charge at 30 days, two at 31, three and the cancel at 32, and `-race` is quiet. Either half alone isn't enough: a mutex without Wait still lets the check run before the callback; Wait without a mutex is still reported as a race.

## Answer
- Charges happen at exactly 30, 31 and 32 days, and the cancel right after the third; the test checks at exactly 30, 31 and 32 days, the same instants.
- At each of those instants the test goroutine and the timer's callback goroutine wake together, and their order isn't fixed; `runtime.Gosched()` only yields, it doesn't wait for the callback, so sometimes the check runs first and sees one charge too few (or no cancel).
- `-race` reports a data race on `charges` (and `cancelled`): the callbacks write them and the test reads them with no synchronisation; `Gosched` creates no happens-before.
- Fix: replace each `runtime.Gosched()` with `synctest.Wait()`, which waits until every other goroutine in the bubble is durably blocked or done, so the callback has finished before the check; and guard `charges` and `cancelled` with a mutex, since nothing orders a check's read before the next callback's write. The test is then deterministic and race-free.

## Rubric
1. Charges are due at exactly 30, 31 and 32 days (cancel after the third), and the test checks at exactly those same instants.
2. At each instant the test goroutine and the timer callback wake together and run in no fixed order; `runtime.Gosched()` doesn't wait for the callback, so a check can see one charge too few.
3. The test reads `charges` (and `cancelled`) while callback goroutines write them with no synchronisation, so `-race` reports a data race; `Gosched` gives no happens-before.
4. Fix: `synctest.Wait()` instead of `Gosched`, which returns only once every other goroutine in the bubble is durably blocked or done, so the callback has finished before each check; plus a mutex (or atomics) on the shared values, because the next callback's write is still unordered with the check's read.
