// Package serve handles several inputs in one loop.
package serve

// Serve receives from nums and words, whichever has a value, until quit is
// closed. It returns the sum of the numbers and the words in the order they
// arrived.
func Serve(nums <-chan int, words <-chan string, quit <-chan struct{}) (sum int, got []string) {
	for {
		select {
		case n := <-nums:
			sum += n
		case w := <-words:
			got = append(got, w)
		case <-quit:
			return sum, got
		}
	}
}
