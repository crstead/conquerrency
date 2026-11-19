package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// preflight returns the dns failure, and once every check has finished,
// certs and migrations are still blocked sending results no one will
// receive: synctest fails with "blocked goroutines remain".
func TestPreflightLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if err := preflight(checks); err == nil || err.Error() != "dns: no such host" {
			t.Errorf("preflight = %v, want dns: no such host", err)
		}
		time.Sleep(time.Second)
	})
}
