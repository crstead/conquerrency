package billing

import (
	"testing"
	"testing/synctest"
)

// checkDunning checks that the Reminders made by newDunning send their
// reminders at the right times, and reports with t.Errorf (or t.Fatalf)
// every way they don't. Each reminder newDunning's Reminders sends is a
// call of the email func it's given. It runs inside a synctest bubble.
func checkDunning(t testing.TB, newDunning func(email func(invoice string)) Reminders) {
	t.Helper()
	// TODO
}

func TestDunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checkDunning(t, func(email func(string)) Reminders { return NewDunning(email) })
	})
}
