package keys

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var idpKeys = Keys{"k1": "s3cret", "k2": "n3wer"}

func token(user, keyID string) Token {
	return Token{User: user, KeyID: keyID, Sig: Sign(idpKeys[keyID], user)}
}

func TestNewDoesNotFetch(t *testing.T) {
	var calls atomic.Int32
	New(func() (Keys, error) { calls.Add(1); return idpKeys, nil })
	if n := calls.Load(); n != 0 {
		t.Errorf("New fetched the keys %d times, want 0: they're fetched on first use", n)
	}
}

func TestChecksTokens(t *testing.T) {
	v := New(func() (Keys, error) { return idpKeys, nil })
	if err := v.Verify(token("ana", "k1")); err != nil {
		t.Errorf("Verify(good k1 token) = %v, want nil", err)
	}
	if err := v.Verify(token("bo", "k2")); err != nil {
		t.Errorf("Verify(good k2 token) = %v, want nil", err)
	}
	forged := Token{User: "eve", KeyID: "k1", Sig: Sign("guess", "eve")}
	if err := v.Verify(forged); !errors.Is(err, ErrBadToken) {
		t.Errorf("Verify(forged token) = %v, want ErrBadToken", err)
	}
	if err := v.Verify(Token{User: "eve", KeyID: "k9", Sig: "x"}); !errors.Is(err, ErrBadToken) {
		t.Errorf("Verify(unknown key) = %v, want ErrBadToken", err)
	}
}

func TestRetriesUntilAFetchSucceeds(t *testing.T) {
	down := errors.New("identity provider: 503")
	var calls atomic.Int32
	v := New(func() (Keys, error) {
		if calls.Add(1) <= 3 {
			return nil, down
		}
		return idpKeys, nil
	})
	for i := range 3 {
		if err := v.Verify(token("ana", "k1")); !errors.Is(err, down) {
			t.Fatalf("Verify %d during the outage = %v, want the fetch error", i+1, err)
		}
	}
	for range 10 {
		if err := v.Verify(token("ana", "k1")); err != nil {
			t.Fatalf("Verify after the outage = %v, want nil", err)
		}
	}
	if n := calls.Load(); n != 4 {
		t.Errorf("keys fetched %d times, want 4: three failures, then one success and no more", n)
	}
}

// Callers that arrive while the keys are being fetched wait for that
// fetch and use its keys.
func TestOneFetchForTheFirstBurst(t *testing.T) {
	var calls atomic.Int32
	started := make(chan struct{}, 100)
	release := make(chan struct{})
	v := New(func() (Keys, error) {
		calls.Add(1)
		started <- struct{}{}
		<-release
		return idpKeys, nil
	})
	var wg sync.WaitGroup
	for range 30 {
		wg.Go(func() {
			if err := v.Verify(token("ana", "k2")); err != nil {
				t.Errorf("Verify = %v, want nil", err)
			}
		})
	}
	<-started
	time.Sleep(20 * time.Millisecond) // let the other callers arrive
	close(release)
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Errorf("keys fetched %d times for the first burst of requests, want 1", n)
	}
}

// While the identity provider is down, many requests arrive at once: it
// never gets two key requests at once, and every caller gets the error.
func TestOutageUnderLoad(t *testing.T) {
	down := errors.New("identity provider: 503")
	var inFlight, most atomic.Int32
	var calls atomic.Int32
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	v := New(func() (Keys, error) {
		n := inFlight.Add(1)
		defer inFlight.Add(-1)
		for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
		}
		if calls.Add(1) == 1 {
			started <- struct{}{}
			<-release
		}
		return nil, down
	})
	var wg sync.WaitGroup
	for range 30 {
		wg.Go(func() {
			if err := v.Verify(token("ana", "k1")); !errors.Is(err, down) {
				t.Errorf("Verify during the outage = %v, want the fetch error", err)
			}
		})
	}
	<-started
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	if m := most.Load(); m != 1 {
		t.Errorf("the identity provider got %d key requests at once, want 1", m)
	}
}
