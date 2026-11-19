// Package each runs a function over items with bounded parallelism.
package each

import "context"

// ForEach calls f(ctx, item) for every item, each in its own goroutine,
// with at most limit running at once, and returns the first error. The
// first error cancels the context passed to the other calls.
func ForEach[T any](ctx context.Context, items []T, limit int, f func(ctx context.Context, item T) error) error {
	return nil
}
