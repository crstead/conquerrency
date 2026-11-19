package main

import (
	"fmt"
	"sync"
)

// validate checks one record: negative values are invalid.
func validate(r int) error {
	if r < 0 {
		return fmt.Errorf("record %d is negative", r)
	}
	return nil
}

// validateAll validates every record concurrently and returns the errors.
func validateAll(records []int) []error {
	errs := make(chan error, 3)
	var wg sync.WaitGroup
	for _, r := range records {
		wg.Go(func() {
			if err := validate(r); err != nil {
				errs <- err
			}
		})
	}
	wg.Wait()
	close(errs)

	var out []error
	for err := range errs {
		out = append(out, err)
	}
	return out
}

func run() {
	fmt.Println(len(validateAll([]int{4, -1, 7, -2, 9, -3})))
	fmt.Println(len(validateAll([]int{-1, -2, -3, -4, 5})))
}

func main() {
	run()
}
