// Package batch groups items into batches.
package batch

import "time"

// Batch passes the items from in to flush in batches of up to size, in
// order. A batch is flushed when it is full, or maxWait after its first
// item arrived if it isn't full by then. When in is closed, Batch flushes
// what's left and returns. It never flushes an empty batch.
func Batch[T any](in <-chan T, size int, maxWait time.Duration, flush func([]T)) {
}
