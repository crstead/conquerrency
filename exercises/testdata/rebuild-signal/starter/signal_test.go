package rebuild

import (
	"testing"
	"testing/synctest"
)

func TestRequestsWhileBusy(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		s := New()
		s.Request() // a file changed
		s.Request() // another one changed before the worker got round to it
		s.Wait()    // one rebuild covers both
	})
}
