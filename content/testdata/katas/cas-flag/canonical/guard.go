// Package guard runs a function only if no other is running.
package guard

import "sync/atomic"

// Guard lets one function run at a time and refuses the rest. Its zero
// value is ready to use. It is safe for concurrent use.
type Guard struct {
	running atomic.Bool
}

// TryRun calls f and returns true, unless another TryRun on g is still
// running; then it returns false at once without calling f.
func (g *Guard) TryRun(f func()) bool {
	if !g.running.CompareAndSwap(false, true) {
		return false
	}
	defer g.running.Store(false)
	f()
	return true
}
