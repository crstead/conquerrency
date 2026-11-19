Write a `Store` that loads its settings lazily, once, and is safe for concurrent use: `New(read)` returns one, and `Settings()` returns the settings parsed from what `read()` returns, along with any error.

- Build the loader in `New` with `sync.OnceValues`, wrapping a function that calls `read` and then the given `parse` (in `parse.go`, already written). `Settings` just calls it. No `sync.Once`, no mutex.
- `New` doesn't call `read`. The first `Settings` call reads and parses; every caller that arrives meanwhile waits for it, and all callers, then and later, get the same map and error.
- Errors are cached too: if `read` fails, or `parse` does, `Settings` returns that error (from `read` as is, or wrapped so `errors.Is` finds it) on that call and every later one, without reading again.
- If `read` panics, every `Settings` call panics, not just the first.
