`errgroup.WithContext` gives the group a context that is cancelled when the first function returns an error, and `Wait` returns that first error. Every later error is thrown away, whatever it says.

Here `warmUsers` fails first, at 50ms, so `Wait` returns `users: connection refused`. Products' `context.Canceled` and images' `images: bucket not found` come later and are dropped.

Cancelling the context is all the first error does. It doesn't stop any goroutine (Go has no way to stop one from outside): each function has to notice the cancellation and return by itself, and `Wait` still waits for every one of them.

- `warmProducts` checks `ctx.Err()` only between pages. At 50ms it's in the middle of its first page, so it finishes that page (at 100ms, `pagesLoaded` is 1), sees the cancellation at its next check and returns `context.Canceled`.
- `warmImages` never looks at `ctx`. It sleeps its full 1.5s and then returns its own error, which is dropped.

So `warm` returns only at 1.5s, and the program prints `startup failed after 1.5s: users: connection refused`. Cancellation is cooperative: the group stops only as fast as its slowest function notices.

To stop within about 50ms, every wait must be able to end on cancellation too. Replace each `time.Sleep(d)` with:

```go
select {
case <-time.After(d):
case <-ctx.Done():
	return ctx.Err()
}
```

In real code that means passing `ctx` down to every blocking call (database queries, HTTP requests, bucket reads). Then products stops in the middle of its page and images as soon as users fails, and `Wait` returns about 50ms in.

## Answer
It prints `startup failed after 1.5s: users: connection refused`.

- `Wait` returns the first error any function returned, users' at 50ms; images' later error and products' `context.Canceled` are discarded.
- The first error only cancels the group's context; it doesn't stop goroutines, and `Wait` waits until every function has returned.
- Products notices only at its next check, after finishing the page in progress, so it stops at 100ms having loaded one page. Images never looks at `ctx` and runs its full 1.5s, which is what `Wait` waits for.
- Fix: make every wait also end on cancellation (`select` on `time.After` and `ctx.Done()`, or pass `ctx` to the real calls), in both warmers; then it fails about 50ms in.

## Rubric
1. It prints `startup failed after 1.5s: users: connection refused`: `Wait` returns the first error (users', at 50ms) and discards the later ones, images' error and products' `context.Canceled`.
2. The first error only cancels the group's context; nothing stops the other goroutines, and `Wait` returns only once every function has returned, so it waits for the slowest.
3. Products notices only at its next check, after finishing the page in progress (one page loaded, 100ms in); images ignores `ctx` and runs its full 1.5s, which sets the total.
4. Fix: every blocking step must also wait on `ctx.Done()` (a `select` with the timer, or `ctx` passed to the real calls), so both warmers return within about 50ms of the failure.
