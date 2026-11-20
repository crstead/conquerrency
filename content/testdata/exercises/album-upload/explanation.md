A plain `errgroup.Group` collects the first error and waits, but it has no context of its own, so a failure doesn't tell anyone anything. Every upload was given the caller's `ctx`, which nothing cancels when `cake.jpg` fails. The other uploads run to the end, the photos still waiting for a slot are started and uploaded too, and only then does `Wait` return the error.

`errgroup.WithContext(ctx)` returns a group and a context derived from `ctx`. The group cancels that context as soon as one of its functions returns an error. The fix has two halves, and both are needed:

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(4)
for _, p := range photos {
	g.Go(func() error { return upload(ctx, p) })
}
return g.Wait()
```

- Create the group with `WithContext`.
- Pass the group's context to each upload. Shadowing `ctx` makes that hard to forget here (it's a trap if `ctx` is used after `Wait`, since `Wait` cancels it).

The running uploads see the cancellation and return `ctx.Err()`. The ones still waiting for a slot are started by `g.Go` as slots free up, but their context is already done, so they return at once.

`Wait` still waits for every function to return, and it returns the first error recorded, the failed upload's. The called-off uploads' `context.Canceled` comes later and is dropped. If the caller's own `ctx` ends first, the group's context ends with it, and the first error is the caller's `ctx.Err()`.

Tempting fixes that fail:

- `g, _ := errgroup.WithContext(ctx)` while still passing the caller's `ctx` to `upload`: the group's context is cancelled, but no upload is listening to it.
- Returning as soon as the group's context is done (`select` on `Wait`'s result and `ctx.Done()`): the called-off uploads are still running, tidying up partial uploads, when `UploadAll` returns. Cancelling asks them to stop; only `Wait` knows they have.

## Rubric
1. A plain `errgroup.Group` cancels nothing: the uploads have the caller's `ctx`, so after a failure the others run to completion and the waiting ones still start, and only then does `Wait` return.
2. Use `errgroup.WithContext` and give each upload the group's context, which is cancelled at the first error, so running and not-yet-started uploads stop at once.
3. `Wait` both waits for every upload to return and returns the first error (the real failure, not a later `context.Canceled`), so `UploadAll` mustn't return before it.
