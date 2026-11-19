The plan is right: close `lines` after every sender has finished, so the writer's `range` ends. The mistake is that the same `WaitGroup` counts the writer too.

The three server goroutines send their six lines, the writer receives each one, and the server goroutines return. The counter is now 1: the writer.

The writer is still in `for l := range lines`, waiting for a next line or a close. It only returns once `lines` is closed.

`merge` is blocked in `wg.Wait`, waiting for the writer to return, and the close comes after `wg.Wait`. The writer waits for the close, and the close waits for the writer.

Nothing else can make progress, so the runtime aborts with `fatal error: all goroutines are asleep - deadlock!`. Nothing is printed. It happens on every run.

The close must wait for the **senders** only. The receiver is not a sender, so it doesn't belong in that count. Wait for it separately, after the close:

```go
var writer sync.WaitGroup
writer.Go(func() {
	for l := range lines {
		combined = append(combined, l)
	}
})
wg.Wait()
close(lines)
writer.Wait()
```

Now `wg.Wait` returns once the six lines are sent, `lines` is closed, the writer's range ends, and `writer.Wait` returns. The program prints `merged 6 lines`.

The second wait matters too. Without it, `merge` could read `combined` before the writer has appended the last line: a data race, and a count that can be too low.

## Answer
It deadlocks: the program crashes with `fatal error: all goroutines are asleep - deadlock!` and prints nothing.

- The three server goroutines have sent all six lines and returned.
- The writer is blocked in `range lines`, which only ends when `lines` is closed.
- `merge` is blocked in `wg.Wait`, because the `WaitGroup` also counts the writer, so `close(lines)` is never reached.
- Fix: count only the senders in `wg`, and wait for the writer separately after `close(lines)` (a second `WaitGroup` or a done channel); it then prints `merged 6 lines`.

## Rubric
1. It deadlocks (the runtime reports all goroutines asleep) and prints nothing, on every run.
2. The server goroutines have sent all their lines and returned; the writer is blocked in `range lines`, which only ends when `lines` is closed.
3. `merge` is blocked in `wg.Wait` because the same `WaitGroup` counts the writer, so the close it waits to do never happens: each side waits on the other.
4. Fix: the `WaitGroup` before the close must count only the senders; wait for the writer separately after `close(lines)`, so `merge` reads `combined` only once the writer is done; it then prints `merged 6 lines`.
