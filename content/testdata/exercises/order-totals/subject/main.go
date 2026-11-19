package main

import "fmt"

// stream sends each order's quantity on a new channel, in order, and closes
// the channel after the last one.
func stream(qtys []int) <-chan int {
	ch := make(chan int)
	go func() {
		for _, q := range qtys {
			ch <- q
		}
		close(ch)
	}()
	return ch
}

// total adds up the quantities until the channel is closed.
func total(qtys <-chan int) int {
	sum := 0
	for {
		q := <-qtys
		if q == 0 {
			return sum
		}
		sum += q
	}
}

func run() (int, int) {
	monday := total(stream([]int{2, 5}))
	tuesday := total(stream([]int{3, 0, 4})) // one order was cancelled
	return monday, tuesday
}

func main() {
	fmt.Println(run())
}
