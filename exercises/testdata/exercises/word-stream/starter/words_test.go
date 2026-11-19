package words

import (
	"testing"
	"testing/synctest"
)

func TestLongest(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		if got, want := Longest("the quick brown fox"), "quick"; got != want {
			t.Errorf("Longest = %q, want %q", got, want)
		}
	})
}
