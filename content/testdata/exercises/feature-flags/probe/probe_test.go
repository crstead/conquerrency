package main

import "testing"

// A flag with no prerequisites never reaches the inner Enabled call.
func TestEnableWithoutDependencies(t *testing.T) {
	f := NewFlags(nil)
	if err := f.Enable("dark-mode"); err != nil || !f.Enabled("dark-mode") {
		t.Fatalf("Enable(dark-mode) = %v; enabled %v", err, f.Enabled("dark-mode"))
	}
}

// Enable holds f.mu and calls Enabled, which locks f.mu again. A
// sync.Mutex isn't reentrant, so the goroutine waits for itself for ever
// and the test binary hits its timeout.
func TestEnableWithDependencyDeadlocks(t *testing.T) {
	run()
}
