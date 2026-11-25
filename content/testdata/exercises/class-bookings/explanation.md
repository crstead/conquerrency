Every access to `booked` is atomic, so there's no data race, and the race detector is silent. But `Book` is a check-then-act. It loads the count, decides there's room, charges the card, and only then adds 1. Each step is atomic. The sequence isn't. While the first customer's card is being charged, every other customer loads the same old count and also sees room. Twenty customers check before anyone has added, and all twenty are booked into a class of twelve.

An atomic operation is indivisible on its own. Two of them in a row are two separate steps, with a gap between them that other goroutines can use. The check and the claim have to be *one* step, and that's what `CompareAndSwap` is for. Take the place first, then charge:

```go
for {
	n := c.booked.Load()
	if n >= c.places {
		return ErrFull
	}
	if c.booked.CompareAndSwap(n, n+1) {
		break // the place is ours
	}
	// someone else changed the count since we read it: read it again
}
if err := c.charge(customer); err != nil {
	c.booked.Add(-1) // give the place back
	return err
}
return nil
```

`CompareAndSwap(n, n+1)` only succeeds if the count is still `n`. A caller that loses goes round the loop again and checks again with the new count. Reserving before charging is what lets a refused customer go uncharged. The cost is that a place is held during a charge that may fail, so another customer can be turned away in the meantime. That's normal for "sold out, try again".

`if c.booked.Add(1) > c.places { c.booked.Add(-1); return ErrFull }` is also correct, as long as the refusal undoes its `Add`. A `sync.Mutex` held around the check and the claim works too. Don't hold it around the charge, though, or every booking waits for every other customer's card.

Tempting fixes that fail:

- **Checking again after the charge**: there's still a gap between the second check and the `Add`, and a customer refused at that point has already been charged.
- **`Add` first, without undoing it on refusal**: the class never overbooks, but every refused customer leaves 1 in the count for good, so `Booked` is wrong and cancelled places can never be resold.

## Rubric
1. Each access to `booked` is atomic, so there's no data race, but loading, charging and then adding is a check-then-act: many callers see the same count with room left before any of them adds, and all are booked.
2. Fix: check and claim the place in one step with a `CompareAndSwap(n, n+1)` loop, retrying when the count changed, before charging, and give it back with `Add(-1)` if the charge fails (or `Add(1)` first and undo it if over the limit, or a mutex around the check and the claim).
3. Re-checking after the charge still has a gap and charges customers it then refuses; an `Add` that isn't undone on refusal leaves the count too high.
