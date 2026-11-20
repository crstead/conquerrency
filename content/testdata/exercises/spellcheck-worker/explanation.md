The first document, `teh cat sat`, has one typo, and `run` receives the count, so the first line is `typos: 1`.

The second document is handed over: the send `docs <- ...` completes because `checker` is waiting in its `select`. `checker` is now in the `docs` case, counts the typos and blocks on `results <- typos(doc)`. `run` never receives from `results` again; it cancels and moves on.

`checker` watches `ctx.Done()`, but only in its `select`, while it waits for the next document. While it is blocked on the send to `results` it isn't in that `select`, so closing the `Done` channel doesn't wake it. `results` is unbuffered and nothing will ever receive, so it blocks forever: a leak.

`NumGoroutine` counts main plus that stuck checker: `goroutines: 2`. The program exits straight after, which hides the leak; in an editor that opens and closes many documents, each close at the wrong moment leaves a goroutine behind.

The fix is to watch `ctx` at every blocking step, including the send:

```go
case doc := <-docs:
	select {
	case results <- typos(doc):
	case <-ctx.Done():
		return
	}
```

Then the cancel releases `checker` from the send, it returns, and the program prints `goroutines: 1`. (A buffer on `results` would also let this one send complete, but it only covers as many unread results as it has room for.)

## Answer
It prints `typos: 1` then `goroutines: 2`.

- The first count is received; the second document is accepted, so `checker` is blocked on `results <- typos(doc)` when `run` cancels and stops receiving.
- `checker` only watches `ctx.Done()` while waiting for a document; blocked on the send, it never sees the cancel, so it blocks forever and leaks, and `NumGoroutine` counts it with main.
- Fix: make the send a `select` with a `<-ctx.Done()` case that returns; the program then prints `goroutines: 1`.

## Rubric
1. It prints `typos: 1` and `goroutines: 2`.
2. When `run` cancels, `checker` is blocked sending the second count on the unbuffered `results`, which nothing will receive; it only watches `ctx.Done()` in the `select` that waits for documents, so the cancel doesn't reach it and it leaks.
3. Every blocking step must watch `ctx`: the send becomes a `select` on `results <- ...` and `<-ctx.Done()`, after which the program prints `goroutines: 1`.
