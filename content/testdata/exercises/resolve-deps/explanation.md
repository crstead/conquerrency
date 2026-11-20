With `SetLimit(n)`, `g.Go` takes one of `n` slots before it starts the goroutine, and blocks until a slot is free. The goroutine gives its slot back only when its function returns. A slot is held for the whole function, not just for the download.

Here each `visit` calls `g.Go` for the dependencies it finds, while it is still running, and so while it still holds its own slot.

With a limit of 2:

1. `main` calls `g.Go` for webapp, which takes slot 1, then waits in `g.Wait`.
2. The webapp visit downloads its manifest and calls `g.Go` for router, which takes slot 2. Its next `g.Go`, for orm, finds both slots taken and blocks.
3. The router visit downloads its manifest and calls `g.Go` for urlparse. Both slots are still taken, so it blocks too.

Each slot is held by a visit that is waiting for a slot, and a slot is freed only when its visit returns. `main` waits in `g.Wait` for them. Nothing can move, and the runtime aborts with `fatal error: all goroutines are asleep - deadlock!` before anything is printed. It happens on every run: nothing can free a slot between steps 2 and 3.

The first-error cancellation can't help. Nothing has failed, and a cancelled context wouldn't wake a goroutine blocked in `g.Go` anyway.

With a limit of 8 it works because this project has only 7 packages: at most 7 visits ever exist, so `g.Go` never has to wait for a slot. It isn't fixed. The deadlock comes back as soon as enough visits that still have dependencies to start hold every slot at once, and with a bigger project or a smaller limit that will happen. The limit is meant to protect the registry, not to be larger than any dependency graph.

The rule: don't wait for a slot while holding one. Two fixes keep the limit on downloads:

- Limit only the download. Use an unlimited group, and a semaphore held just around `fetchManifest`:
  ```go
  sem := make(chan struct{}, limit)
  // in visit:
  select {
  case sem <- struct{}{}:
  case <-ctx.Done():
  	return ctx.Err()
  }
  deps, err := fetchManifest(ctx, pkg)
  <-sem
  ```
  A visit that waits for a slot holds nothing, and every slot holder is downloading, which always finishes.
- Use `g.TryGo`, which starts the goroutine only if a slot is free and otherwise returns `false` at once. When it returns `false`, the visit resolves that dependency itself: `if !g.TryGo(f) { if err := visit(d); err != nil { return err } }`. Nothing ever waits for a slot.

## Answer
It deadlocks: `fatal error: all goroutines are asleep - deadlock!`, with nothing printed.

- A slot is held for the whole `visit`, and `visit` calls `g.Go` while it still holds its own slot.
- The webapp visit holds one slot and has started router in the other; it then blocks in `g.Go` for orm. The router visit blocks in `g.Go` for urlparse. `main` waits in `g.Wait`.
- Each slot is freed only when its visit returns, and both visits are waiting for a slot, so none can ever go on; it happens on every run.
- With a limit of 8 it works only because this graph never has more than 7 visits, so `g.Go` never waits; a bigger graph or a smaller limit deadlocks again.
- Fix: never wait for a slot while holding one. Limit just the download with a semaphore around `fetchManifest` in an unlimited group, or use `g.TryGo` and resolve the dependency in the current goroutine when no slot is free.

## Rubric
1. It deadlocks every time (`all goroutines are asleep`, nothing printed): webapp's and router's visits hold both slots and each is blocked in `g.Go` waiting for a free one, while `main` waits in `g.Wait`.
2. The cause: with `SetLimit`, a goroutine holds its slot until its function returns, and `visit` calls `g.Go` from inside the group, so it waits for a slot while holding one.
3. A limit of 8 only hides it: this graph never has more than 7 visits, so `g.Go` never waits; a bigger graph or smaller limit deadlocks again.
4. Fix: don't wait for a slot while holding one, e.g. limit only `fetchManifest` with a semaphore in an unlimited group, or use `TryGo` and do the visit inline when no slot is free.
