A batch is written in two places: when it fills up, and when its timer fires `maxWait` after its first reading. When the merged channel closes, `Run` simply returns. Whatever is in `batch` at that moment, the readings that came in since the last write, is dropped: it isn't full, its timer hasn't fired yet, and once `Run` returns nothing will ever write it. Unless a shift happens to end exactly on a batch boundary, its last readings are lost, which is the auditors' gap.

A batcher has three ways to end a batch, not two: full, timed out, and end of input. The third is the one that's easy to forget, because the code works fine all day and only loses data at shutdown:

```go
case r, ok := <-in:
	if !ok {
		if len(batch) > 0 {
			write(batch)
		}
		return
	}
```

The length check matters. If the last batch was just written for being full (or by its timer), `batch` is empty, and writing it would be an empty write, which costs a write and may be rejected by the database. The timer needs no attention: it's stopped by the `defer`, and if it had been running, its batch is the one being written now.

The fan-in is fine as it is. The merged channel closes only after every sensor's goroutine has forwarded its last reading, so when `Run` sees it closed, every reading is either written or in `batch`.

Tempting fixes that fail:

- `write(batch)` without the length check: an empty write at the end of most shifts.
- Waiting for the timer before writing the tail. The readings get written, but up to `maxWait` late, and `Run` doesn't return when the shift ends.

## Rubric
1. When the merged channel closes, `Run` returns without writing the batch it has: the readings since the last write are neither full nor timed out yet, and are lost.
2. Fix: on close, write what's left straight away, then return.
3. Only if the batch isn't empty, since the last batch may just have been written for being full or by its timer.
