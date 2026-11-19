// Package gen streams values over a channel.
package gen

// Emit returns an unbuffered channel on which a goroutine it starts sends
// items, in order, and then closes the channel.
func Emit[T any](items []T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for _, v := range items {
			out <- v
		}
	}()
	return out
}

// Collect receives every value from ch, in order, until ch is closed, and
// returns them.
func Collect[T any](ch <-chan T) []T {
	var got []T
	for v := range ch {
		got = append(got, v)
	}
	return got
}
