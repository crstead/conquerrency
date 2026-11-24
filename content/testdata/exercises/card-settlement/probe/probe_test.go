package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// The slow settlements finish their work but block for ever recording it:
// synctest fails with "blocked goroutines remain".
func TestSettlementsOutliveShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		run(10*time.Millisecond, 100*time.Millisecond, 50*time.Millisecond, 300*time.Millisecond)
	})
}
