`Result` calls `q.cond.Wait()` straight away, without checking whether the quote has already been priced. `Wait` parks the goroutine until a later `Signal` or `Broadcast`. A `sync.Cond` has no memory: a `Broadcast` with nobody waiting wakes nobody and leaves no trace, so a goroutine that starts waiting after it waits for the next one.

- Tom Osei is a new driver: the rating engine takes 200ms. The page takes 20ms, so `Result` is already waiting when the pricing goroutine broadcasts. It wakes up and prints `Tom Osei: £612.40 a year`.
- Priya Raman is a returning customer, priced from the cache at once. The pricing goroutine stores the premium and broadcasts while the page is still being built, with no one waiting, so the wake-up is lost. 20ms later `Result` calls `Wait` and waits for a broadcast that will never come.

The pricing goroutine has finished, and main is parked in `Result`'s `Wait`. No goroutine is left that could wake it, so the runtime aborts with `fatal error: all goroutines are asleep - deadlock!` after the first line. It happens on every run. In a real server, with other goroutines running, it wouldn't crash: that request would just hang, and its goroutine would leak, every time a quote is priced faster than its page.

The team's tests passed because their stub took a second, so `Result` always started waiting before the broadcast. The bug depends on which comes first. `Signal` instead of `Broadcast` changes nothing, and nor does broadcasting before `Unlock`: either way the wake-up comes before anyone waits, and goes nowhere.

A `Cond` is only a way to wait for a change in some state guarded by the lock. The state must say whether the thing being waited for has happened, and the waiter checks it, under the lock, before waiting and again after every wake-up:

```go
type Quote struct {
	mu      sync.Mutex
	cond    *sync.Cond
	done    bool
	premium int
	err     error
}

// in the pricing goroutine
q.mu.Lock()
q.premium, q.err, q.done = premium, err, true
q.mu.Unlock()
q.cond.Broadcast()

func (q *Quote) Result() (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for !q.done {
		q.cond.Wait()
	}
	return q.premium, q.err
}
```

If the quote is already priced, `Result` sees `done` and never waits. If not, it waits. Because `done` is set under the same lock, the broadcast can't fall between the check and the `Wait`. `Broadcast` is right here, since every caller of `Result` should wake, and calling `Result` again returns at once.

For a one-off result like this, a channel closed when the price is stored does the same job with less code. A closed channel remembers that it's closed, so a receive after the close returns at once, and any number of goroutines can wait on it, or `select` on it together with a context.

## Answer
It prints `Tom Osei: £612.40 a year` and then crashes with `fatal error: all goroutines are asleep - deadlock!`, on every run.

- `Result` waits without checking whether the quote is already priced. For Priya Raman the price comes from the cache at once, so the pricing goroutine broadcasts while the page is still being built and no one is waiting. The broadcast is lost, and 20ms later `Result` waits for one that never comes. The pricing goroutine has finished, and main is stuck in `Result`'s `Wait`.
- The tests passed because the slow stub meant `Result` was always waiting before the broadcast. A `Cond` doesn't remember wake-ups, so `Signal`, or broadcasting before unlocking, wouldn't help.
- Fix: a `done` flag set under the lock with the price, and `Result` waits only `for !q.done`, under the lock; or close a channel when the price is ready.

## Rubric
1. It prints the first quote and then deadlocks (all goroutines asleep): main is waiting in `Result` for the second quote, and the pricing goroutine that broadcast has already finished.
2. The returning customer is priced before `Result` starts waiting, and a `Cond` has no memory: a `Broadcast` with no waiters is lost, so `Result` waits for ever. `Signal` or broadcasting under the lock doesn't change that.
3. The tests passed because their slow stub made `Result` wait before the broadcast: the bug depends on which comes first.
4. Fix: record that the quote is done in state guarded by the lock, and have `Result` wait only `for !done` under the lock (or close a channel when the price is ready).
