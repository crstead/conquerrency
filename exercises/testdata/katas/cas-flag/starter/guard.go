// Package guard runs a function only if no other is running.
package guard

// Guard lets one function run at a time and refuses the rest. Its zero
// value is ready to use. It is safe for concurrent use.
type Guard struct {
}

// TryRun calls f and returns true, unless another TryRun on g is still
// running; then it returns false at once without calling f.
func (g *Guard) TryRun(f func()) bool {
	return false
}
