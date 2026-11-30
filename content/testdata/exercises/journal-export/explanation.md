`JE-0413` doesn't balance (1200.00 of debits, 1120.00 of credits), so its worker logs the rejection at once and returns, without ever calling `InTurn(2, ...)`. Meanwhile the others format their entries, which takes 10ms a line:

- 0ms: `JE-0413 rejected: debits 1200.00, credits 1120.00`.
- 20ms: `JE-0411` (turn 0) posts, `JE-0411 posted: 2 lines, 1500.00`; `next` becomes 1. `JE-0414` (turn 3) is ready too, but it isn't its turn, so it waits.
- 30ms: `JE-0412` (turn 1) posts, `JE-0412 posted: 3 lines, 360.00`; `next` becomes 2, and the broadcast wakes `JE-0414`, which checks `next != 3` and waits again.
- 40ms: `JE-0415` (turn 4) waits.

Turn 2 belonged to the worker that returned. Nobody will ever set `next` to 3, so the workers for `JE-0414` and `JE-0415` wait in `InTurn` for ever, and `postAll`'s `wg.Wait()` waits for them. Every goroutine is blocked, and the runtime aborts with `fatal error: all goroutines are asleep - deadlock!` after the three lines. `export done` is never printed. It happens on every run. In a long-running service it wouldn't crash: the export would hang, with its goroutines leaked.

The `Sequencer` is fine as far as it goes: it waits in a `for` loop, under the lock, and changes `next` under the lock. What it can't do is notice a waiter that is waiting for something no one will ever do. A condition variable only reports changes made by other goroutines. If the goroutine that was meant to make the change has gone, no `Broadcast` will help. Every protocol built on `Wait` needs every path, including errors and panics, to make the change the waiters depend on.

`Signal` would make it worse. Here each worker waits for a different condition (its own turn) on the same `Cond`. `Signal` wakes one waiter, and nothing says it will be the worker whose turn is next. If it wakes another, that worker sees it isn't its turn and waits again, and the wake-up meant for the next worker is gone. That worker then sleeps for ever, and the export hangs even when every entry balances. (Go's implementation wakes waiters in the order they started waiting. So the export hangs whenever, as the turn passes on, the next worker is already waiting behind a later one.) `Broadcast` wakes them all and lets each check. That costs a few wasted wake-ups, but it is correct. Waking exactly the right one would need a `Cond` (or a channel) per turn.

The fix is for every worker to take its turn, whatever happens to its entry. For instance, the worker decides what to post and always calls `InTurn`:

```go
wg.Go(func() {
	var row string
	err := e.validate()
	if err == nil {
		row = format(e)
	}
	seq.InTurn(i, func() {
		if err != nil {
			fmt.Fprintf(log, "%s rejected: %v\n", e.Ref, err)
			return
		}
		io.WriteString(ledger, row)
	})
})
```

To keep later changes from bringing it back, make passing the turn on unconditional. Have `InTurn` advance `next` and broadcast in a `defer`, so a panicking `post` still passes it on. And structure the worker so that it can't return before its turn: compute a result or an error first, then always take the turn. A `Skip(i)` that the worker must remember to call on every error path is easy to forget. Alternatively, drop the ordering from the workers altogether: each writes its row or error into slot `i` of a slice, and after `wg.Wait()` `postAll` posts the slots in order. Nothing waits on anyone else, so nothing can be stranded.

## Answer
It prints `JE-0413 rejected: debits 1200.00, credits 1120.00`, `JE-0411 posted: 2 lines, 1500.00` and `JE-0412 posted: 3 lines, 360.00`, then crashes with `fatal error: all goroutines are asleep - deadlock!`, on every run.

- The rejected entry's worker returns without taking turn 2, so `next` stops at 2. The workers for `JE-0414` and `JE-0415` wait in `InTurn` for turns 3 and 4 for ever, and `run` waits in `postAll`'s `wg.Wait()` for them.
- `Signal` would be wrong: the workers wait for different conditions on one `Cond`, and `Signal` may wake a worker whose turn it isn't. That worker waits again, the next worker is never woken, and the export can hang even with every entry valid.
- Fix: every worker takes its turn, posting its row or logging its rejection inside `InTurn`. To keep it that way, advance the turn in a `defer` in `InTurn`, and structure the worker so that it always reaches `InTurn` (or collect results into slots and post them in order after `wg.Wait()`).

## Rubric
1. It prints the rejection and the first two entries, then deadlocks (all goroutines asleep): the workers for `JE-0414` and `JE-0415` wait in `InTurn` for turns that never come, and `run` waits for them in `wg.Wait()`.
2. The rejected entry's worker returns without taking its turn, so `next` never passes 2: a `Cond` waiter can only be woken by someone changing the state, and here the goroutine meant to change it has gone.
3. `Signal` would be wrong: the workers wait for different turns on one `Cond`, so `Signal` can wake a worker whose turn it isn't, and the one whose turn it is then waits for ever, even with every entry valid.
4. Fix: every worker takes its turn whatever happens (logging the rejection or posting inside its turn), made robust by passing the turn on unconditionally, e.g. with a `defer` in `InTurn` and a worker that always reaches `InTurn`, or by collecting results into slots and posting them in order afterwards.
