// Package batch groups items into batches.
package batch

import "time"

// Batch passes the items from in to flush in batches of up to size, in
// order. A batch is flushed when it is full, or maxWait after its first
// item arrived if it isn't full by then. When in is closed, Batch flushes
// what's left and returns. It never flushes an empty batch.
func Batch[T any](in <-chan T, size int, maxWait time.Duration, flush func([]T)) {
	t := time.NewTimer(maxWait)
	t.Stop()
	defer t.Stop()

	var batch []T
	send := func() {
		flush(batch)
		batch = nil // a new slice for the next batch: flush keeps this one
	}
	for {
		select {
		case v, ok := <-in:
			if !ok {
				if len(batch) > 0 {
					send()
				}
				return
			}
			batch = append(batch, v)
			if len(batch) == 1 {
				t.Reset(maxWait) // the clock starts with the batch's first item
			}
			if len(batch) == size {
				t.Stop()
				send()
			}
		case <-t.C:
			send()
		}
	}
}
