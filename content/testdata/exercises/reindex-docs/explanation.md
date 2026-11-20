The error handling looks complete: every function in the group returns its error, `list` and `index` honour the group's context, and `Wait` returns the first error. The step that doesn't honour it is the lister's `ids <- id`.

When indexing a document fails, the group cancels its context. The other workers are inside `index`, which returns `ctx.Err()`, so they return too. Each worker receives at most one more ID after the cancellation and fails on it at once, and then no goroutine receives from `ids` again.

The lister is usually already blocked on its next unbuffered send by then, because listing is fast and the workers are the bottleneck. No receiver will ever come. It never returns, so it never closes `ids`, and `g.Wait` waits for it forever. Under the race detector a test run then hangs until it times out; under `synctest` it's reported at once as a deadlock. The same happens when the caller's context is cancelled. Only a successful run (every ID received) or a listing error (the lister returns by itself) gets out.

The first-error pattern relies on every function in the group being able to return once the context is cancelled, and that covers every blocking step, including sends between members of the group. So make the send a `select`:

```go
select {
case ids <- id:
case <-ctx.Done():
	return ctx.Err()
}
```

Once the context is done, the lister returns (closing `ids` on the way out), and `Wait` returns the first error, the real one, because the lister's `ctx.Err()` comes after it and is discarded.

Tempting fixes that fail:

- Buffering `ids`: the lister runs further ahead, then blocks on a full buffer just the same. With millions of documents, no buffer is big enough.
- Checking `ctx.Err()` before each send: the lister is typically already blocked in the send when the workers stop, and a check before it doesn't wake it.
- Running the lister in a plain `go` statement outside the group: `Wait` stops waiting for it, so `Reindex` returns, but the lister is left blocked in its send forever, and a listing error is no longer reported.

## Rubric
1. After the first error, the workers return (their `index` honours the cancelled context) and stop receiving, so the lister blocks forever on its unbuffered `ids <- id`; it never returns, and `g.Wait` waits for it forever.
2. Every blocking step of every function in the group must also end on the group's context: the send becomes a `select` on `ids <- id` and `<-ctx.Done()`, returning `ctx.Err()`.
3. A buffer only delays the block, a `ctx.Err()` check before the send misses a lister already blocked in it, and moving the lister out of the group leaks it instead of waiting for it.
