package registry

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
)

func TestCheckInAndLookup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := New()
		defer r.Close()
		r.CheckIn("cam-1", "10.0.0.5:554")
		r.CheckIn("lock-2", "10.0.0.9:8080")
		r.CheckIn("cam-1", "10.0.1.7:554") // moved
		if addr, err := r.Lookup("cam-1"); addr != "10.0.1.7:554" || err != nil {
			t.Errorf("Lookup(cam-1) = %q, %v, want 10.0.1.7:554, nil", addr, err)
		}
		if addr, err := r.Lookup("lock-2"); addr != "10.0.0.9:8080" || err != nil {
			t.Errorf("Lookup(lock-2) = %q, %v, want 10.0.0.9:8080, nil", addr, err)
		}
		if _, err := r.Lookup("doorbell-3"); !errors.Is(err, ErrNotFound) {
			t.Errorf("Lookup(unknown) = %v, want ErrNotFound", err)
		}
	})
}

func TestEverythingFailsAfterClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := New()
		r.CheckIn("cam-1", "10.0.0.5:554")
		r.Close()
		for range 10 {
			if err := r.CheckIn("cam-9", "10.0.0.6:554"); !errors.Is(err, ErrClosed) {
				t.Fatalf("CheckIn after Close = %v, want ErrClosed", err)
			}
			if _, err := r.Lookup("cam-1"); !errors.Is(err, ErrClosed) {
				t.Fatalf("Lookup after Close = %v, want ErrClosed", err)
			}
		}
	})
}

func TestHandlersRunningDuringShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := New()
		for i := range 10 {
			r.CheckIn(fmt.Sprint("dev-", i), fmt.Sprintf("10.0.0.%d:80", i))
		}
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() {
				id := fmt.Sprint("dev-", i%10)
				for n := 0; ; n++ {
					var err error
					if n%3 == 0 {
						err = r.CheckIn(id, fmt.Sprintf("10.0.1.%d:80", n%250))
					} else {
						_, err = r.Lookup(id)
					}
					if errors.Is(err, ErrClosed) {
						return
					}
					if err != nil {
						t.Errorf("CheckIn/Lookup of %s while Close was running = %v, want nil or ErrClosed", id, err)
						return
					}
				}
			})
		}
		r.Close()
		wg.Wait()
	})
}
