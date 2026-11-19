`offers` is unbuffered, so each shop's send completes only when another goroutine receives it at the same moment. The only receiver is the `range` in `cheapest`, and it comes after `wg.Wait`.

So all three shop goroutines get their quote and block on `offers <- quote(s)`. `wg.Go` calls `Done` only when a goroutine's function returns, which needs its send to complete, so the counter stays at 3 and `cheapest` is blocked in `wg.Wait`.

The shops wait for a receiver, and the receiver waits for the shops to finish. Nothing else can make progress, and the runtime aborts with `fatal error: all goroutines are asleep - deadlock!`.

Nothing is printed. It happens on every run: no order of events lets a send complete before the range starts.

The fix is to receive while the shops are still sending, and close the channel once they've all sent. The close still has to wait for `wg.Wait`, so move the wait and the close into a goroutine of their own, and range straight away:

```go
go func() {
	wg.Wait()
	close(offers)
}()
for o := range offers { ... }
```

Each send now meets the range. When the last shop has sent and returned, `wg.Wait` returns, the channel is closed, and the range ends. The program prints `cheapest: bolt at 899 cents`.

Merely moving the `range` above `wg.Wait(); close(offers)` doesn't work: the range receives all three offers, but it only ends when `offers` is closed, and the close comes after the range, so it deadlocks there instead.

Buffering the channel with `make(chan offer, len(shops))` also works here, since every send then fits without a receiver, but it relies on knowing how many sends there will be.

## Answer
It deadlocks: the program crashes with `fatal error: all goroutines are asleep - deadlock!` and prints nothing.

- Each of the three shop goroutines is blocked sending its offer on the unbuffered `offers`, because nothing receives until after `wg.Wait`.
- `cheapest` is blocked in `wg.Wait`, because each goroutine's `Done` only happens after its send completes.
- Fix: run `wg.Wait(); close(offers)` in a separate goroutine (`go func() { wg.Wait(); close(offers) }()`) and range over `offers` straight away; it then prints `cheapest: bolt at 899 cents`.

## Rubric
1. It deadlocks (the runtime reports all goroutines asleep) and prints nothing, on every run.
2. Every shop goroutine is blocked on its send on the unbuffered `offers`, because the only receive (the `range`) comes after `wg.Wait`.
3. `cheapest` is blocked in `wg.Wait`, because a goroutine is only counted done after its send completes: each side waits on the other.
4. Fix: do `wg.Wait(); close(offers)` in a separate goroutine and range over `offers` immediately, so sends meet receives and the close still comes after the last send; it then prints `cheapest: bolt at 899 cents`.
