package fraud

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// The service has been failing, and the breaker's trial is in flight when
// an operator forces the breaker open. The trial then succeeds: the
// breaker must stay forced open until the operator resets it.
func TestForceOpenDuringTrial(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		down := true
		s := New(func(Payment) (int, error) {
			if down {
				return 0, errors.New("504 gateway timeout")
			}
			time.Sleep(2 * time.Second)
			return 12, nil
		})
		p := Payment{ID: "pay_1", AmountCents: 4999, Country: "IE"}
		for range 5 {
			s.Score(p)
		}
		time.Sleep(time.Minute)
		down = false
		done := make(chan struct{})
		go func() {
			defer close(done)
			s.Score(p) // the trial
		}()
		time.Sleep(time.Second)
		s.ForceOpen()
		<-done
		if got := s.State(); got != "forced open" {
			t.Errorf("after the trial ended, State = %q, want \"forced open\"", got)
		}
	})
}
