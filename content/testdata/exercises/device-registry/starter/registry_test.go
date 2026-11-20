package registry

import (
	"errors"
	"testing"
	"testing/synctest"
)

func TestLookupAfterClose(t *testing.T) {
	// synctest reports a deadlock at once instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		r := New()
		if err := r.CheckIn("thermostat-7", "10.0.4.17:8443"); err != nil {
			t.Fatalf("CheckIn = %v", err)
		}
		r.Close()
		// A request handler that was still running during shutdown.
		if _, err := r.Lookup("thermostat-7"); !errors.Is(err, ErrClosed) {
			t.Errorf("Lookup after Close = %v, want ErrClosed", err)
		}
	})
}
