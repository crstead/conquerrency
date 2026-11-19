A receive from a closed channel never blocks: it returns the zero value with `ok == false` immediately, every time it is tried. So once a channel is closed, its case in a `select` is always ready. `mergeAll` assumes each channel's close shows up once, but it shows up on every pass round the loop.

`fast` sends 1, 2 and 3 a millisecond apart and closes after about 3ms; `slow` won't send its first value until 100ms.

`mergeAll` receives 1, 2 and 3. On the next pass `fast` is closed and `slow` isn't ready, so the select takes the `fast` case: `closed` becomes 1. On the pass after that the same thing happens again, and `closed` becomes 2.

The loop ends and `mergeAll` returns `[1 2 3]`, having counted `fast`'s close twice and never received from `slow`. The program prints `[1 2 3]`.

The lost values aren't the only damage. At 100ms `slow`'s goroutine tries `ch <- 10` on an unbuffered channel that nobody will ever receive from again, so it blocks forever and never reaches its `close`: a goroutine leak.

Here `main` exits straight after printing, so the leak isn't visible, but in a long-running program the goroutine and its channel would never be freed.

The fix is to turn a channel's case off once it has closed. A receive from a nil channel blocks forever, so a select never chooses a nil channel's case:

```go
for a != nil || b != nil {
	select {
	case v, ok := <-a:
		if !ok {
			a = nil
			continue
		}
		out = append(out, v)
	case v, ok := <-b:
		if !ok {
			b = nil
			continue
		}
		out = append(out, v)
	}
}
```

Then it prints `[1 2 3 10 20]` and both producer goroutines finish.

The colleague's flags give the right result, `[1 2 3 10 20]`, but they don't turn anything off: after `fast` closes, its case is still always ready, so the select keeps taking it, the loop does nothing and goes round again, and the goroutine spins at full speed until `slow` closes.

Measured, that is about 200ms of CPU for the 200ms spent waiting for `slow`, against a few milliseconds at most with the nil version, which simply blocks on `slow`.

## Answer
It prints `[1 2 3]`.

- A closed channel is always ready in a select, returning the zero value with `ok == false` every time.
- After receiving 1, 2 and 3, `fast` is closed and `slow` won't send for about 100ms, so the select takes the closed `fast` case on two passes in a row: `closed` reaches 2 from `fast` alone and `mergeAll` returns without ever receiving from `slow`.
- Beyond the missing 10 and 20, `slow`'s goroutine blocks forever on `ch <- 10`, since no one will receive from it again, so it never closes its channel and leaks.
- Fix: when a channel reports closed, set it to nil (a nil channel's case is never chosen) and loop `for a != nil || b != nil`; it then prints `[1 2 3 10 20]`.
- The flags suggestion returns the right values but is not a good fix: the closed channel's case stays ready, so the loop spins, using a full CPU core until `slow` closes.

## Rubric
1. It prints `[1 2 3]`.
2. A closed channel is always ready, so the select takes `fast`'s closed case on every pass while `slow` isn't ready; its close is counted twice and the loop ends before `slow` sends anything.
3. `slow`'s goroutine is then blocked forever on its send of 10, with no receiver ever coming, so it never closes its channel and is leaked.
4. Fix: set a closed channel to nil to disable its case (a nil channel is never ready) and loop while either is non-nil, which prints `[1 2 3 10 20]`; flags give the right values but leave the closed case ready, so the loop busy-spins until the other channel closes.
