`payments-v2` has no prerequisites, so `Enable` locks `f.mu`, skips the loop, sets the flag and unlocks on return. It prints `payments-v2: <nil>`.

`one-click-checkout` requires `payments-v2`. `Enable` locks `f.mu` and, inside the loop, calls `f.Enabled("payments-v2")`, which calls `f.mu.Lock()` again. A `sync.Mutex` has no idea which goroutine holds it, and it is not reentrant: a second `Lock` waits until the mutex is unlocked, even when the caller is the goroutine already holding it. `Enable` would unlock only when it returns, which it can't do until `Enabled` returns. The goroutine waits for itself.

It is the only goroutine, so the runtime aborts with `fatal error: all goroutines are asleep - deadlock!` after the first line. It happens every run. It also happens only on the path where a flag has prerequisites, which is how this kind of bug slips past a quick test.

A `sync.RWMutex` doesn't help. `Enable` changes the map, so it must take the write lock, and `RLock` waits while a writer holds the lock. It's the same self-deadlock with different names. (Read locks don't nest safely either: an `RLock` taken while holding one can block behind a waiting writer.)

The usual fix is to separate locking from the work: a lower-case helper that assumes the caller holds the lock, used by both methods.

```go
// enabled reports whether a flag is on. f.mu must be held.
func (f *Flags) enabled(name string) bool { return f.on[name] }

func (f *Flags) Enabled(name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.enabled(name)
}
```

`Enable` then calls `f.enabled(dep)`. The prerequisite check and the update happen under one lock, so no one can turn `payments-v2` off between the check and setting `one-click-checkout`. Unlocking before calling `Enabled` and locking again afterwards would avoid the deadlock, but would lose exactly that guarantee. With the fix it prints `payments-v2: <nil>` and `one-click-checkout: <nil>`.

## Answer
It prints `payments-v2: <nil>` and then crashes with `fatal error: all goroutines are asleep - deadlock!`.

- Enabling `one-click-checkout` locks `f.mu` in `Enable`, then calls `Enabled`, which locks `f.mu` again. `sync.Mutex` isn't reentrant, so the second `Lock` waits for the first to be released, which only happens when `Enable` returns: the goroutine is blocked on itself.
- An `RWMutex` wouldn't help: `Enable` holds the write lock, and `RLock` waits while a writer holds it.
- Fix: move the lookup into an unexported `enabled` helper that expects the lock to be held, call it from both `Enabled` (which locks) and `Enable` (which already holds the lock); it then prints `one-click-checkout: <nil>` too.

## Rubric
1. It prints the first line and then deadlocks (all goroutines asleep) on every run: `Enable` holds `f.mu` and calls `Enabled`, which locks `f.mu` again.
2. A `sync.Mutex` is not reentrant: locking it again from the goroutine that holds it waits for itself to unlock, for ever.
3. Switching to an `RWMutex` with `RLock` in `Enabled` doesn't help, because `RLock` waits while `Enable` holds the write lock.
4. Fix: an unexported helper that assumes the lock is held, used by `Enable` under its lock (keeping the check and the update atomic) and wrapped with locking by `Enabled`.
