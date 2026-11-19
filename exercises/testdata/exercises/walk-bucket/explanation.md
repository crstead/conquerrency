Every walker sends files on `out`, so every walker is a sender. The `WaitGroup` only counts the root's walker: subfolders are walked with a plain `go walk(...)`.

The root's walker lists the top folder, starts the subfolder walkers, sends its own files and returns. The counter drops to 0, so `out` is closed while the subfolder walkers are still listing. The caller's range ends without their files, and if the program is still running when they get to a send, it panics with "send on closed channel".

The close must wait for every walker, and here the walkers aren't all known up front: each one discovers more. So each walker must be counted in by the walker that starts it, before it starts:

```go
if e.IsDir {
	wg.Go(func() { walk(e.Path) })
}
```

This is safe even though `wg.Wait` is already running in the closer. The parent is still counted itself when it adds the child, so the counter goes from at least 1 to at least 2 and can't touch 0 in between. It reaches 0 only when the last walker returns, and that walker started no children it hasn't already counted.

The limit is a separate concern. A slot from the buffered `sem` is held around `list` only, never while waiting for something else, so every walker can always finish its listing and give its slot back.

Tempting fixes that fail:

- `wg.Add(1)` at the start of each child's goroutine. It counts the child only once it runs, and by then its parent may have returned and called `Done`. The counter reaches 0 between the two and `out` is closed early, just as in the starter. Whether it happens depends on scheduling, so a run can pass by luck, but the race detector reports the `Add` racing with the `Wait`, and the `WaitGroup` can panic with "WaitGroup is reused before previous Wait has returned".
- Taking a child's slot in the parent before starting it, and releasing it when the child's walk returns. That limits walkers, not listings: a walker holds its slot while it takes slots for its own subfolders. With a small `limit` every slot ends up held by a walker waiting for another slot, and everything deadlocks.
- Letting each walker wait for its subfolders with a `WaitGroup` of its own, then closing `out` when the root's walk returns. Counting this way is fine, but if the walker still holds its slot while it waits, its children can't get one: with `limit` 1 the root holds the only slot and waits for a child that can never list.

## Rubric
1. Every walker sends on `out`, so every walker must be counted before the close: the starter counts only the root's walker, so `out` is closed while subfolder walkers still have files to send.
2. Count each walker in the parent before starting it (`wg.Go`, or `wg.Add(1)` before `go`); this is safe while `wg.Wait` is running because the parent is still counted, so the counter can't reach 0 until the last walker returns.
3. `wg.Add(1)` inside the child's goroutine is wrong: the parent may already have called `Done`, so the counter can reach 0 early and `out` is closed early, depending on scheduling.
4. Hold a `sem` slot only around `list`: holding it while taking slots for subfolders, or while waiting for them, deadlocks once every slot is held by a waiting walker.
