The shared carrier call runs under the context of whichever caller happened to start it. Every tab's quote shares that one call, but its lifetime is the first tab's. Close that tab, and its context is cancelled, the carrier call ends with `context.Canceled`, and the group hands that error to everyone sharing the call: the shopper who's still looking at checkout in the other tab sees "quote cancelled". The same happens with deadlines: a caller with a short deadline that starts the call cuts it short for callers with longer ones.

There's a second problem the other way round. A tab that joins the call in flight waits on `<-c.done` alone, so closing it does nothing: its request hangs on until the carrier answers, however long that takes. And the starter can only leave because of the bug above.

A call that's shared doesn't belong to any one caller, so two things change:

- The call gets a context of its own. `context.WithoutCancel(ctx)` keeps the request's values (trace ids and the like) but not its cancellation or deadline, and `context.WithTimeout` on top of that bounds it by `carrierTimeout`. Without that timeout, a carrier that hangs would hold the call, and everyone waiting on it, for ever.
- Every caller waits in the same way, on the call or on its own context, whichever comes first:

```go
select {
case <-c.done:
	return c.q, c.err
case <-ctx.Done():
	return Quote{}, ctx.Err()
}
```

For the starter to wait like that too, it can't be the one running `fn`, so `do` starts the call in a goroutine of its own. That goroutine deletes the call from the map and closes `done` when the carrier returns, whether anyone is still waiting or not. If every caller has left, the call still runs to the end (or to its timeout), and its result is simply dropped; the next quote for the cart makes a new call.

Tempting fixes that fail:

- Detaching the context but keeping the old `do`. The carrier call is no longer cut short, but no caller can leave: closed tabs wait for the carrier, the starter included.
- Letting waiters `select` on their context while the starter still runs `fn` itself. The joiners can leave, but the starter can't: it's stuck in the carrier call until it ends.
- `context.Background()` for the call. It's no longer anyone's, but nothing ends it either.

## Rubric
1. The shared carrier call uses the context of the caller that started it, so when that caller's tab is closed (or its deadline passes) the call is cancelled and every caller sharing it gets `context.Canceled`.
2. The call needs a context of its own: detached from every caller (`context.WithoutCancel`, or `context.Background()`) and bounded by `carrierTimeout`.
3. Each caller, the starter included, waits on either the call's `done` or its own `ctx.Done()`, so it can leave at once without affecting the others; that means running the call in a goroutine of its own, which removes it from the map and closes `done` when it finishes.
