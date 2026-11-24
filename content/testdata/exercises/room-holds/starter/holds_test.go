package rooms

import (
	"testing"
	"testing/synctest"
)

// checkHolds checks that the Holder made by newHolds releases rooms at
// the right moment, and reports with t.Errorf (or t.Fatalf) every way it
// doesn't. Each release is a call of the onRelease func it's given. It
// runs inside a synctest bubble.
func checkHolds(t testing.TB, newHolds func(onRelease func(room string)) Holder) {
	t.Helper()
	// TODO
}

func TestHolds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checkHolds(t, func(onRelease func(string)) Holder { return NewHolds(onRelease) })
	})
}
