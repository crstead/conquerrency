package main

import (
	"fmt"
	"sync"
)

// Flags holds the feature flags of a web shop. Request handlers check them
// from many goroutines while an admin turns them on and off.
type Flags struct {
	mu       sync.Mutex
	on       map[string]bool
	requires map[string][]string // a flag may only be on while these are
}

func NewFlags(requires map[string][]string) *Flags {
	return &Flags{on: map[string]bool{}, requires: requires}
}

// Enabled reports whether a flag is on.
func (f *Flags) Enabled(name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.on[name]
}

// Enable turns a flag on, provided every flag it requires is already on.
func (f *Flags) Enable(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, dep := range f.requires[name] {
		if !f.Enabled(dep) {
			return fmt.Errorf("%s needs %s", name, dep)
		}
	}
	f.on[name] = true
	return nil
}

func run() {
	f := NewFlags(map[string][]string{
		"one-click-checkout": {"payments-v2"},
	})
	fmt.Println("payments-v2:", f.Enable("payments-v2"))
	fmt.Println("one-click-checkout:", f.Enable("one-click-checkout"))
}

func main() {
	run()
}
