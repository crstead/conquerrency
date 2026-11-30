Every waiting passenger is parked in `g.cond.Wait()`. `Open` sets `open` and calls `Signal`, which wakes exactly one of them. That passenger takes the lock, sees `open` and boards. Nobody wakes the others: `Wait` doesn't look at `open` by itself, it only returns when someone calls `Signal` or `Broadcast`. So they wait for ever, even though boarding is open. Only a passenger who arrives later boards, because it finds `open` already true and never waits.

The rule of thumb:

- `Signal` when any one waiter can use the change, and using it takes it away from the others, such as one item added to a queue.
- `Broadcast` when the change may let more than one waiter go ahead, or when waiters wait for different things on the same `Cond`. Opening the gate lets everyone through, so `Open` must `Broadcast`.

The loop in `Board` matters as much. A woken passenger doesn't run at once: it first has to get the lock back. By then the agent may have called `Hold`, so boarding is closed again. And a `Cond` may be broadcast for other reasons, if another feature ever shares it. Waking only means "something changed, look again", so `Wait` always goes in a `for` loop that checks the condition, with the lock held, both before waiting and after every wake-up.

Holding the lock while changing `open` matters too. A passenger checks `open` and calls `Wait` without letting go of the lock in between (`Wait` only releases it once the passenger is on the waiting list). So an `Open` that sets `open` under the lock can't fall into that gap, and its `Broadcast` can't be missed. Calling `Broadcast` just after `Unlock`, as here, is fine for the same reason.

Tempting fixes that fail:

- Moving `Signal` inside the lock. Where it's called doesn't change how many it wakes: still one.
- `Broadcast` with `if !g.open { g.cond.Wait() }`. Everyone wakes when boarding opens, but a passenger woken while boarding is on hold, or for any other reason, boards anyway.
- Polling (`Unlock`, `time.Sleep`, `Lock` in a loop). Everyone does board in the end, but late, and every waiting passenger keeps waking up for nothing.

## Rubric
1. `Signal` wakes only one waiting goroutine, so when boarding opens just one passenger boards and the rest wait for ever, as nothing else will wake them.
2. `Open` must `Broadcast`, since opening the gate lets every waiting passenger go ahead.
3. `Wait` belongs in a `for` loop that rechecks the condition under the lock: a woken passenger may find boarding on hold again by the time it gets the lock.
