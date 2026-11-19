// Package collect runs tasks in parallel and reports every failure.
package collect

import (
	"errors"
	"sync"
)

// Run runs every task in its own goroutine, waits for all of them, and
// returns their errors joined with errors.Join, in task order. It returns
// nil if no task failed.
func Run(tasks []func() error) error {
	errs := make([]error, len(tasks))
	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Go(func() { errs[i] = task() })
	}
	wg.Wait()
	return errors.Join(errs...)
}
