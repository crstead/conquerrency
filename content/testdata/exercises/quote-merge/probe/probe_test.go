package main

import (
	"testing"
	"testing/synctest"
)

// The cancel stops the NYSE forwarder, but Tokyo's forwarder is waiting to
// receive and never sees it, so the closer waits in wg.Wait for good:
// synctest fails with "blocked goroutines remain".
func TestMergeLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
