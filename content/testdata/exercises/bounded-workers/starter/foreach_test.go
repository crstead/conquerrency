package limit

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
)

func TestForEachCallsEveryItem(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var got []int
		ForEach([]int{1, 2, 3, 4, 5}, 2, func(n int) {
			mu.Lock()
			got = append(got, n)
			mu.Unlock()
		})
		slices.Sort(got)
		if want := []int{1, 2, 3, 4, 5}; !slices.Equal(got, want) {
			t.Errorf("work called with %v, want %v", got, want)
		}
	})
}
