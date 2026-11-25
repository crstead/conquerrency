`sync.Once` runs its function once, full stop. It counts the function as done when it returns, whether the fetch inside it worked or not. The first `Verify` hit the outage, the error was stored next to the `Once`, and every later call returned that stored error without fetching again. A moment's outage became permanent.

`Once` (and `sync.OnceValues`) suits setup whose failure is final. When a failure should be retried, keep your own "loaded" state, set only on success, and hold a mutex across the check *and* the fetch:

```go
func (v *Verifier) keySet() (Keys, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.loaded {
		keys, err := v.fetch()
		if err != nil {
			return nil, err // loaded stays false: the next call retries
		}
		v.keys, v.loaded = keys, true
	}
	return v.keys, nil
}
```

Holding the lock during the fetch is what gives one fetch at a time and makes the first burst of callers wait for it. After a success, the waiting callers find `loaded` set and use the keys. After a failure, each waiting caller tries again in turn. Once the keys are loaded, every call still takes the lock briefly. If that ever mattered, an `atomic.Pointer[Keys]` checked before the lock would make the loaded case lock-free.

Tempting fixes that fail:

- **`sync.OnceValues(fetch)`**: it caches the error along with the value, so a failed fetch is never retried. It's the same bug in a tidier form.
- **Resetting the `Once` after a failure** (`v.once = sync.Once{}`): this writes the `Once` (and `err`) while other goroutines may be inside `Do` on it or reading `err`. That's a data race, and a `Once` must not be copied or overwritten once in use.
- **Locking only the check and the store**, with the fetch outside the lock: no race, and failures are retried, but every caller that finds no keys fetches them at the same moment. The first burst sends the identity provider a request per handler.

## Rubric
1. `Once` counts its function as done even when the fetch inside it failed, so the error is cached and returned forever; `sync.OnceValues` caches the error the same way.
2. Fix: a mutex held across the check and the fetch, with a "loaded" flag (or non-nil keys) set only when the fetch succeeds, so there's one fetch at a time, callers that arrive meanwhile wait for it, and a failure is retried by a later call.
3. Overwriting the `Once` after a failure is a data race with callers inside `Do`; fetching outside the lock lets every caller of the first burst fetch at once.
