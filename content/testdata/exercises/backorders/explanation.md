`Reserve` checks `ctx.Err()` only when it wakes up, and `Wait` only returns when someone calls `Signal` or `Broadcast`. A `sync.Cond` knows nothing about contexts: a deadline passing or a cancellation wakes nobody. So an order whose customer gives up stays parked in `Wait` until the next delivery of anything happens to wake it. If none comes, it waits for ever, holding a request goroutine. When the product is discontinued, that is every waiting order.

The fix is to make the context's end a wake-up. `context.AfterFunc` runs a function when the context is done, and it returns a `stop` function that unregisters it:

```go
if s.units[sku] < n {
	stop := context.AfterFunc(ctx, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.cond.Broadcast()
	})
	defer stop()
}
for s.units[sku] < n {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.cond.Wait()
}
```

Three details matter:

- **The callback takes the lock before it broadcasts.** The order checks `ctx.Err()` and then calls `Wait` while holding the lock. A broadcast without the lock could land between the two: the check saw a live context, the wake-up came before the order was waiting, and the order then waits for ever. With the lock, the broadcast comes either before the check, which then sees the error, or once the order is waiting.
- **`Broadcast`, not `Signal`.** All orders share one `Cond`, and `Signal` wakes one waiter, which may be another order. That order finds its stock still missing and waits again, while the cancelled one sleeps on. Waking everyone costs a few rechecks, and every order's loop rechecks anyway.
- **`stop` when `Reserve` returns.** A batch reserves many lines under one long-lived context. A goroutine per call that waits on `<-ctx.Done()` stays blocked after `Reserve` returns, one per call, until the context ends. That is a goroutine leak. `AfterFunc` starts nothing until the context is done, and `stop` removes the registration, so even a callback that is never run isn't kept with the context.

The loop has the shape every `Cond` wait needs. Each time round, with the lock held, it checks the condition (enough stock) and any reason to give up (`ctx.Err()`), and only then waits. The same `for` loop is what makes the extra wake-ups from other orders' cancellations harmless. A channel-based design (a channel closed on each delivery, selected on together with `ctx.Done()`) works too, and gets cancellation for free from `select`.

Tempting fixes that fail:

- A goroutine per waiting order that waits for `ctx.Done()` and broadcasts. Cancellation works, but each one lives as long as the context, so a long batch piles them up.
- `AfterFunc` that calls `Signal`. A cancelled order can stay waiting if an earlier order gets the wake-up.
- Polling (`Unlock`, `time.Sleep`, `Lock` in a loop). Nothing hangs, but deliveries and cancellations are noticed late, and every waiting order keeps waking up for nothing.

## Rubric
1. A `sync.Cond` has no cancellation: `Wait` returns only on `Signal` or `Broadcast`, so an order whose context is done stays waiting (possibly for ever) until a delivery happens to wake it; `ctx.Err()` is only checked after a wake-up.
2. The context's end must wake the waiters, e.g. with `context.AfterFunc`, and it must `Broadcast` under the lock: without the lock the wake-up can fall between the `ctx.Err()` check and `Wait` and be lost; with `Signal` it can go to a different order.
3. Nothing must outlive `Reserve`: call the `stop` that `AfterFunc` returns (a goroutine per call waiting on `ctx.Done()` leaks one per call while a long-lived context lives).
4. The wait stays a `for` loop that rechecks stock and `ctx.Err()` under the lock after every wake-up, so other orders' wake-ups are harmless.
