package queue

import (
	"slices"
	"testing"
	"testing/synctest"
)

func TestEnqueueReceivesAll(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		var got []string
		for j := range Enqueue([]string{"a", "b", "c"}) {
			got = append(got, j)
		}
		if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
