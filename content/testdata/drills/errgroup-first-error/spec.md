Write `FetchAll(ctx, urls, fetch)` with `golang.org/x/sync/errgroup`: it calls `fetch` for every URL, each in its own goroutine, all at the same time, and returns the bodies in input order.

- Use `errgroup.WithContext`, and pass its context to every `fetch`, so that the first `fetch` to fail cancels the others.
- If any `fetch` fails, return the first error and a nil slice; otherwise return every body and a nil error.
- Return only once every `fetch` has returned, even after an error.
- `urls` may be empty; then return an empty slice and no error.
