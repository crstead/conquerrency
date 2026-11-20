The deposit works: `run` updates `accounts` and replies, and the program prints `alice has 100`.

For the transfer, `main` sends the request and waits on its reply channel. `run` receives it and, to check the balance, calls `l.Balance`, the public method, from inside the owner goroutine. `Balance` sends a new request on `l.reqs` and waits for its answer.

The only goroutine that ever receives from `l.reqs` is `run`, and `run` is the one sending. An unbuffered send needs a receiver, so `run` blocks in its own send, waiting for itself. `main` waits for the transfer's reply, which `run` will never send. Nothing else is running, and the runtime aborts with `fatal error: all goroutines are asleep - deadlock!` right after the first line.

A buffer doesn't help. With `make(chan request, 8)`, `run`'s send succeeds because it lands in the buffer, but `Balance` then waits on `<-r.reply`. The request sits in the buffer until `run` gets back to its loop, and `run` is the goroutine waiting. It's the same deadlock one step later.

The rule: the owner must never call the API meant for its clients. Those methods exist to *reach* the owner, and the owner can't wait for itself. Inside `run`, the state is right there, so use it directly:

```go
case transfer:
	if accounts[r.from] < r.amount {
		r.reply <- response{err: errInsufficient}
		continue
	}
```

If a check is needed in several handlers, make it a plain function of the state (`func balanceOf(accounts map[string]int, a string) int`), never a method that sends a request. Then the program prints:

```
alice has 100
alice has 70 <nil>
bob has 30
```

Because the check and the move now happen inside one request, the transfer is also atomic. The same code with a check done by a separate `Balance` request from the caller would let two transfers both pass the check before either moved the money.

## Answer
It prints `alice has 100` and then deadlocks: `fatal error: all goroutines are asleep - deadlock!`.

- The transfer handler calls `l.Balance` from inside `run`, which sends a request on `l.reqs`, and `run` is the only goroutine that receives from it.
- `run` is blocked in that send, waiting for itself; `main` is blocked waiting for the transfer's reply, which `run` would send.
- A buffered channel doesn't fix it: the send succeeds into the buffer, but then `run` waits for the reply to its own request, which only `run` could produce.
- Fix: inside the owner, read the state directly (`accounts[r.from] < r.amount`), never through the client methods; it then prints `alice has 100`, `alice has 70 <nil>`, `bob has 30`.

## Rubric
1. It prints `alice has 100`, then deadlocks: `run` calls `l.Balance`, sending a request that only `run` itself could receive, while `main` waits for the transfer's reply.
2. A buffer doesn't help: the send then succeeds, but `run` blocks waiting for the reply to its own request, which only it could send.
3. Fix: the owner uses its state directly (`accounts[r.from]`, or a plain helper on the map) instead of calling its own client API; it then prints `alice has 70 <nil>` and `bob has 30`.
