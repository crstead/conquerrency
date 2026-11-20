`g, ctx := errgroup.WithContext(ctx)` declares a new `ctx` that shadows the parameter for the rest of the function. From that line on, `ctx` is the group's context, not the caller's.

The group's context is cancelled in two cases: when a function returns an error, and when `Wait` returns, whatever the outcome. The group owns that context, and once `Wait` has returned, the work it was scoped to is over.

All three queries succeed, so `Wait` returns `nil`, but it has just cancelled the group's context. `save(ctx, r)` gets that context, sees `ctx.Err()` is `context.Canceled` and refuses. The program prints `report not saved: context canceled`, every night, with every figure queried successfully.

The writes to `r` are not a data race. Each goroutine writes a different field, and different fields of a struct are different memory locations, so the goroutines don't conflict with each other. `buildReport` reads the fields only after `Wait` returns, and `Wait` returning happens after every function has returned (it waits on a `sync.WaitGroup`), so each write happens before the read. The race detector stays quiet. Reading `r` before `Wait`, or two goroutines writing the same field, would be a race.

The fix is to keep the caller's context for the work after `Wait`. Give the group's context its own name and use it only inside the group:

```go
g, gctx := errgroup.WithContext(ctx)
g.Go(func() error { n, err := query(gctx, 1200); r.Sales = n; return err })
// ... the other two with gctx ...
if err := g.Wait(); err != nil { ... }
return save(ctx, r)
```

It then prints `report saved: {1200 35 80}`. The bug survives code review because `g, ctx := errgroup.WithContext(ctx)` is the idiom in most examples, where nothing uses `ctx` after `Wait`.

## Answer
It prints `report not saved: context canceled`.

- `g, ctx := errgroup.WithContext(ctx)` shadows the caller's `ctx` with the group's context, and `Wait` cancels the group's context when it returns, even when every function succeeded.
- `save` therefore gets a cancelled context and returns `context.Canceled`.
- Not a data race: the goroutines write different fields, and `Wait` returning happens after every function has returned, so the reads after `Wait` are ordered after the writes.
- Fix: name the group's context differently (`g, gctx := ...`), pass `gctx` to the queries and the caller's `ctx` to `save`; it then prints `report saved: {1200 35 80}`.

## Rubric
1. It prints `report not saved: context canceled`: `Wait` cancels the group's context when it returns, even on success, and `save` is given that context because `g, ctx := ...` shadowed the caller's.
2. No data race: each goroutine writes a different field, and `Wait` returning happens after every function has returned, so the reads after it see the writes.
3. Fix: keep the caller's context for work after `Wait` (e.g. `g, gctx := errgroup.WithContext(ctx)`, queries get `gctx`, `save` gets `ctx`); it then prints `report saved: {1200 35 80}`.
