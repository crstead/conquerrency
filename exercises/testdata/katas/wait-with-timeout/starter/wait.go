// Package wait waits for a WaitGroup with a deadline.
package wait

import (
	"sync"
	"time"
)

// WaitTimeout waits for wg to finish, but at most timeout. It reports
// whether wg finished in time.
func WaitTimeout(wg *sync.WaitGroup, timeout time.Duration) bool {
	return false
}
