The starter returns as soon as *either* input is closed. In the example, `quick` is closed with its values already buffered, so `Merge` forwards 1, 2 and 3, sees `quick` closed and closes `out`, long before the slow feed sends 10.

The values still to come on the other input are never received, and the goroutine sending them blocks forever on its next send: a goroutine leak.

Waiting for both inputs means remembering which ones have closed and no longer selecting on them. Two facts make that easy:

- A receive from a closed channel never blocks: it returns the zero value and `ok == false` immediately, every time. So a closed channel's case is always ready, and `select` will keep choosing it.
- A receive from a nil channel blocks forever, so `select` never chooses a nil channel's case.

So when an input closes, set that variable to nil, which turns its case off, and loop while either input is still non-nil:

```go
for a != nil || b != nil {
	select {
	case v, ok := <-a:
		if !ok {
			a = nil
			continue
		}
		out <- v
	case v, ok := <-b:
		...
	}
}
```

Once `a` is nil the select waits on `b` alone, blocked without using any CPU, until `b` sends or closes.

Tempting fixes that fail:

- Keeping `aOpen`/`bOpen` flags and looping `for aOpen || bOpen`. The output is right, but after `a` closes its case stays ready, so the select keeps taking it and `continue`-ing: the goroutine spins at full speed on one CPU core until `b` closes. Under the tests' fake clock it spins forever, because time only moves on once every goroutine is blocked.
- Setting closed inputs to nil but keeping `for { ... }`. Once both are nil, the select has no case that can ever proceed, so it blocks forever and `out` is never closed; a caller ranging over `out` hangs.

Without the single-goroutine constraint, another correct design is one goroutine per input, each ranging over its input and sending to `out`, plus a `sync.WaitGroup` and a goroutine that closes `out` after `wg.Wait()`.

## Rubric
1. The starter returns (and closes `out`) when the first input closes, so the other input's later values are lost and its sender is left blocked forever.
2. A receive from a closed channel succeeds immediately with the zero value, so a closed input's case stays ready; a receive from a nil channel never proceeds, so setting a closed input to nil disables its case.
3. Loop while either input is non-nil and stop when both are nil: with flags instead of nil the loop spins on the closed channel, and with `for {}` the select over two nil channels blocks forever and `out` is never closed.
