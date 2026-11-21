A pipeline stage blocks in two places: waiting for its next input, and waiting for downstream to take its output. On a cancel, it has to get out of both.

In the example, the spectator view reads two lines, then cancels and stops reading. By then `Filter` has already taken the third line (its `ctx.Err()` check passed, the cancel hadn't happened yet) and is blocked on `out <- censor(line)`. Nothing will ever receive it, and the check that would have stopped it is behind it: the goroutine blocks forever and never closes `out`.

The receive has the same problem from the other side. `for line := range in` only ends when `in` closes. If the chat is a live feed that stays open and goes quiet, the stage waits forever for a line that never comes, however long ago `ctx` was cancelled.

Each wait becomes a `select` with `<-ctx.Done()`:

```go
select {
case l, ok := <-in:
	if !ok {
		return
	}
	line = l
case <-ctx.Done():
	return
}
select {
case out <- censor(line):
case <-ctx.Done():
	return
}
```

With `defer close(out)`, every way out of the loop also closes the stage's output, so whatever reads it next sees the end.

Tempting fixes that fail:

- Selecting on the send only, keeping `range in`: nothing blocks on the send any more, but with `in` open and quiet the stage never notices the cancel.
- Selecting on the receive only: a stage that has a line in hand still blocks forever on a send nobody receives.

## Rubric
1. After the spectator view stops reading, the stage is blocked on `out <- censor(line)` with no receiver; the `ctx.Err()` check before it can't help, so it blocks forever and never closes `out`.
2. `range in` also blocks forever if `in` stays open and quiet, so the receive must be a `select` on `in` and `<-ctx.Done()` too.
3. Both the receive and the send must be `select`s with `<-ctx.Done()`, and `defer close(out)` closes the output however the stage stops; fixing only one of them still leaves it stuck.
