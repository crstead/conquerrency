package ids

import (
	"testing"
	"testing/synctest"
)

func TestFirstFree(t *testing.T) {
	// synctest fails with "blocked goroutines remain" if anything the test
	// started is stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		used := map[int]bool{1: true, 2: true, 3: true, 5: true}
		if id, ok := FirstFree(used, 1, 100); id != 4 || !ok {
			t.Errorf("FirstFree = %d, %v, want 4, true", id, ok)
		}
	})
}
