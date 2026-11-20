The starter makes its timeout once, before the loop: `time.After(idle)` fires `idle` after `Import` starts, whatever has happened since. It's a deadline for the whole import, so any upload that takes longer than `idle` is cut off, however steadily its records arrive.

What's wanted is a timeout per wait: how long `Import` may wait for the next record. The clock has to start again each time `Import` goes back to waiting, which is after `save` has returned.

With one timer, that's a `Reset` at the end of the record case:

```go
stalled := time.NewTimer(idle)
defer stalled.Stop()
...
case r, ok := <-records:
	...
	save(r)
	n++
	stalled.Reset(idle)
case <-stalled.C:
	return n, ErrStalled
```

Since Go 1.23 this is all it takes. A timer's channel is unbuffered, and `Reset` guarantees that no value from before the call is received after it. So if the timer ran out during a slow `save`, its value is discarded and doesn't end the import on the next pass. Before Go 1.23 the channel had a buffer of 1 and code had to stop the timer and drain the channel before `Reset`; that idiom isn't needed any more, and it hangs if the value has already been received.

A fresh `case <-time.After(idle):` in the `select` is also correct here, because the `select` is entered exactly when a wait begins. Since Go 1.23 the unfired timers it leaves behind are garbage collected, so it no longer piles up memory either.

Tempting fixes that fail:

- A longer timeout for the whole import. It still cuts off big imports, just later, and a real stall now takes far too long to notice.
- A ticker every `idle` and a flag saying whether a record came in since the last tick. It gives up somewhere between `idle` and twice `idle` after the last record, depending on where in the tick the stall began.
- Resetting the timer as soon as the record arrives, before `save`. A save longer than `idle` lets the timer run out while saving. On the next pass both cases are ready, the next record and the expired timer, and `select` picks one at random, so a busy database sometimes aborts a healthy upload.

## Rubric
1. The starter's `time.After` is made once, before the loop, so it is a deadline for the whole import rather than for each wait: any upload longer than `idle` is cut off.
2. The idle clock has to restart every time `Import` goes back to waiting: `Reset` one timer after each `save` (or a fresh `time.After` in the `select` on every pass), so the timeout fires exactly `idle` after the last record was saved.
3. Since Go 1.23 `Reset` needs no `Stop` and drain first: it guarantees no stale value is received, so a timer that ran out during a slow `save` doesn't end the import; resetting before `save` instead lets the expired timer race with the next record.
