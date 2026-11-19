`for n := range nums` only ends when `nums` is closed. `parse` closes it on its happy path only: at line `"x"` it takes the early `return`, which skips `close(out)`.

So `parse` sends 4, 8 and 15, then returns its error. The wrapper goroutine puts the error into the buffered `errc` (room for 1, so that doesn't block) and exits.

`run` is still in its `range`, waiting for a next number or a close that will never come. It is the only goroutine left and it is blocked, so the runtime aborts with `fatal error: all goroutines are asleep - deadlock!`. Nothing is printed.

The fix is to make the close happen on every path out of `parse`: replace the trailing `close(out)` with `defer close(out)` at the top of the function. Then the range ends after 15, `<-errc` returns the error, and the program prints `27 bad line "x": strconv.Atoi: parsing "x": invalid syntax`.

The habit to take away: a sender that owns a channel should `defer close` it, so early returns and panics can't leave receivers hanging.

## Answer
It deadlocks: the program crashes with `fatal error: all goroutines are asleep - deadlock!` and prints nothing.

- `parse` sends 4, 8 and 15, then returns early with an error at `"x"`, skipping `close(out)`; its goroutine stores the error in the buffered `errc` and exits.
- `run` is blocked in `for n := range nums`, which only ends when `nums` is closed, and no goroutine is left that could send or close.
- Fix: `defer close(out)` at the top of `parse` instead of the `close(out)` at the end; it then prints `27 bad line "x": strconv.Atoi: parsing "x": invalid syntax`.

## Rubric
1. It deadlocks (fatal "all goroutines are asleep"), printing nothing.
2. The early `return` on the bad line skips `close(out)`, so the channel is never closed; the parse goroutine has exited (its error went into the buffered `errc` without blocking).
3. `run` is blocked in `range nums`, which only ends when the channel is closed, and no other goroutine remains to send or close.
4. Closing on every path, e.g. `defer close(out)` at the top of `parse`, fixes it; it then prints the sum 27 followed by the error for line `"x"`.
