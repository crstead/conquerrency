package fraud

import (
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var pay = Payment{ID: "pay_7", AmountCents: 12000, Country: "FR"}

// service is a fake fraud-scoring service the test controls.
type service struct {
	mu    sync.Mutex
	calls int
	fail  bool
	took  time.Duration
}

func (f *service) score(Payment) (int, error) {
	f.mu.Lock()
	f.calls++
	fail, took := f.fail, f.took
	f.mu.Unlock()
	time.Sleep(took)
	if fail {
		return 0, errors.New("503 service unavailable")
	}
	return 40, nil
}

func (f *service) set(fail bool, took time.Duration) {
	f.mu.Lock()
	f.fail, f.took = fail, took
	f.mu.Unlock()
}

func (f *service) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func wantState(t *testing.T, s *Scorer, want, when string) {
	t.Helper()
	if got := s.State(); got != want {
		t.Errorf("%s: State = %q, want %q", when, got, want)
	}
}

func TestBreaker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &service{fail: true}
		s := New(f.score)
		for range 4 {
			s.Score(pay)
		}
		wantState(t, s, "closed", "after 4 failures")
		s.Score(pay)
		wantState(t, s, "open", "after 5 failures")
		time.Sleep(59 * time.Second)
		if _, err := s.Score(pay); !errors.Is(err, ErrOpen) || f.count() != 5 {
			t.Fatalf("Score 59s after opening = %v, with %d calls; want ErrOpen and 5", err, f.count())
		}
		time.Sleep(time.Second)
		s.Score(pay) // failed trial
		wantState(t, s, "open", "after a failed trial")
		time.Sleep(59 * time.Second)
		s.Score(pay)
		if f.count() != 6 {
			t.Fatalf("%d calls, want 6: the cool-down starts over after a failed trial", f.count())
		}
		time.Sleep(time.Second)
		f.set(false, time.Second)
		trial := make(chan error)
		go func() {
			_, err := s.Score(pay)
			trial <- err
		}()
		time.Sleep(100 * time.Millisecond)
		wantState(t, s, "half-open", "during the trial")
		if _, err := s.Score(pay); !errors.Is(err, ErrOpen) {
			t.Errorf("Score during the trial = %v, want ErrOpen", err)
		}
		if err := <-trial; err != nil {
			t.Fatalf("trial = %v, want a score", err)
		}
		wantState(t, s, "closed", "after a successful trial")
		f.set(true, 0)
		for range 4 {
			s.Score(pay)
		}
		wantState(t, s, "closed", "4 failures after a successful trial")
	})
}

func TestForceOpenHoldsUntilReset(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &service{}
		s := New(f.score)
		s.ForceOpen()
		wantState(t, s, "forced open", "after ForceOpen")
		time.Sleep(time.Hour)
		if _, err := s.Score(pay); !errors.Is(err, ErrOpen) || f.count() != 0 {
			t.Errorf("Score an hour after ForceOpen = %v, %d calls; want ErrOpen, 0", err, f.count())
		}
		s.Reset()
		wantState(t, s, "closed", "after Reset")
		if _, err := s.Score(pay); err != nil {
			t.Errorf("Score after Reset = %v, want a score", err)
		}
	})
}

func TestForceOpenDuringTrialHolds(t *testing.T) {
	for _, trialFails := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			f := &service{fail: true}
			s := New(f.score)
			for range 5 {
				s.Score(pay)
			}
			time.Sleep(time.Minute)
			f.set(trialFails, 10*time.Second)
			done := make(chan struct{})
			go func() {
				defer close(done)
				s.Score(pay)
			}()
			time.Sleep(time.Second)
			s.ForceOpen()
			<-done
			wantState(t, s, "forced open", "after a trial that ended after ForceOpen")
			time.Sleep(time.Hour)
			if _, err := s.Score(pay); !errors.Is(err, ErrOpen) {
				t.Errorf("Score an hour later = %v, want ErrOpen", err)
			}
		})
	}
}

func TestResetDuringTrial(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &service{fail: true}
		s := New(f.score)
		for range 5 {
			s.Score(pay)
		}
		time.Sleep(time.Minute)
		f.set(true, 10*time.Second)
		done := make(chan struct{})
		go func() {
			defer close(done)
			s.Score(pay) // a trial that will fail at 10s
		}()
		time.Sleep(time.Second)
		s.Reset()
		wantState(t, s, "closed", "after Reset")
		f.set(false, 0)
		if _, err := s.Score(pay); err != nil {
			t.Errorf("Score after Reset = %v, want a score", err)
		}
		<-done
		wantState(t, s, "closed", "after a trial from before the Reset failed")
	})
}

// Scores that started before a ForceOpen and a Reset fail after the Reset:
// they were about the breaker before the reset, and don't count.
func TestScoresFromBeforeResetDontCount(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &service{fail: true, took: 10 * time.Second}
		s := New(f.score)
		var wg sync.WaitGroup
		for range 5 {
			wg.Go(func() { s.Score(pay) })
		}
		time.Sleep(time.Second)
		s.ForceOpen()
		s.Reset()
		wg.Wait()
		wantState(t, s, "closed", "after 5 scores from before the Reset failed")
		f.set(true, 0)
		for range 4 {
			s.Score(pay)
		}
		wantState(t, s, "closed", "after 4 failures since the Reset")
		s.Score(pay)
		wantState(t, s, "open", "after 5 failures since the Reset")
	})
}

func TestScoreFromBeforeOpeningDoesntClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &service{took: 10 * time.Second}
		s := New(f.score)
		done := make(chan struct{})
		go func() {
			defer close(done)
			s.Score(pay) // succeeds at 10s
		}()
		time.Sleep(time.Second)
		f.set(true, 0)
		for range 5 {
			s.Score(pay)
		}
		<-done
		wantState(t, s, "open", "after a score from before the breaker opened succeeded")
	})
}

// A slow score holds up neither other scores nor the admin console.
func TestSlowScoreHoldsNothingUp(t *testing.T) {
	release := make(chan struct{})
	var mu sync.Mutex
	in := 0
	s := New(func(Payment) (int, error) {
		mu.Lock()
		in++
		mu.Unlock()
		<-release
		return 10, nil
	})
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() { s.Score(pay) })
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			mu.Lock()
			n := in
			mu.Unlock()
			if n == 3 {
				break
			}
			time.Sleep(time.Millisecond)
		}
		s.State()
		s.ForceOpen()
		s.Score(pay)
		s.Reset()
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Error("with scores in flight, 3 scores weren't all running at once, or State, ForceOpen, a refused Score or Reset waited for them")
	}
	close(release)
	<-done
	wg.Wait()
}
