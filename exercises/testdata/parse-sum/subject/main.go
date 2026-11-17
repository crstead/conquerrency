package main

import (
	"fmt"
	"strconv"
)

// parse sends the number on each line to out, in order, and closes out when
// it's done. It stops at the first line that isn't a number.
func parse(lines []string, out chan<- int) error {
	for _, l := range lines {
		n, err := strconv.Atoi(l)
		if err != nil {
			return fmt.Errorf("bad line %q: %w", l, err)
		}
		out <- n
	}
	close(out)
	return nil
}

// run adds up the numbers parse finds, and reports parse's error.
func run(lines []string) (int, error) {
	nums := make(chan int)
	errc := make(chan error, 1)
	go func() { errc <- parse(lines, nums) }()

	sum := 0
	for n := range nums {
		sum += n
	}
	return sum, <-errc
}

func main() {
	fmt.Println(run([]string{"4", "8", "15", "x", "16"}))
}
