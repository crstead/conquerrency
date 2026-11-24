package main

import (
	"testing"
	"testing/synctest"
)

// The three requests overlap, so they share one call and one slice:
// profilePage sorts it in place while the refund checks read it. The race
// detector reports the sort's writes against the checks' reads.
func TestOverlappingRequestsRace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lookups = &group{calls: map[string]*call{}}
		run()
	})
}

// One request at a time: each gets a fresh slice from loadRoles, and there
// is nothing to race on.
func TestOneAtATimeIsFine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lookups = &group{calls: map[string]*call{}}
		if got, want := profilePage("dana"), "admin-readonly, audit, billing, refunds, support"; got != want {
			t.Errorf("profilePage = %q, want %q", got, want)
		}
		if !canRefund("dana") {
			t.Error("canRefund = false, want true")
		}
	})
}
