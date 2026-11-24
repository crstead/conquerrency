package main

import (
	"testing"
	"testing/synctest"
)

// Once eli stops reading, the hub blocks sending him an offer, so it never
// receives his Disconnect, nor the dispatcher's next offer: every goroutine
// in the bubble ends up blocked, and synctest reports the deadlock.
func TestDepartingDriverStopsTheHub(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		run()
	})
}
