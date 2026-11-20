package main

import (
	"testing"
	"testing/synctest"
)

// While alert is notifying, Publish(102) takes f.mu and blocks sending to
// it; alert then blocks in Unsubscribe waiting for f.mu. A sync.Mutex wait
// doesn't count as durably blocked for synctest, so the bubble just hangs
// and the test binary hits its timeout.
func TestUnsubscribeDuringPublishDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
