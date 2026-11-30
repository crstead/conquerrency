package main

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

// autofillFixed is the fix: each provider's goroutine reports its own
// latency, through a recorder that's safe for concurrent use, and nothing
// is shared with the caller.
func autofillFixed(ctx context.Context, postcode string, rec func(string, time.Duration)) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type answer struct {
		address string
		err     error
	}
	answers := make(chan answer, len(providers))
	for _, p := range providers {
		go func() {
			start := time.Now()
			address, err := p.lookup(ctx, postcode)
			rec(p.name, time.Since(start))
			answers <- answer{address, err}
		}()
	}
	var last error
	for range providers {
		a := <-answers
		if a.err == nil {
			return a.address, nil
		}
		last = a.err
	}
	return "", last
}

// Runs first: the fix has no race, and every provider is reported.
func TestFixIsRaceFree(t *testing.T) {
	var mu sync.Mutex
	got := map[string]time.Duration{}
	rec := func(name string, d time.Duration) {
		mu.Lock()
		got[name] = d
		mu.Unlock()
	}
	address, err := autofillFixed(context.Background(), "SW1A 2AA", rec)
	if !strings.HasPrefix(address, "10 Downing Street") || err != nil {
		t.Errorf("autofillFixed = %q, %v", address, err)
	}
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 3 {
		t.Errorf("fixed version reported %d providers, want 3: %v", len(got), got)
	}
}

// The providers that lose are cancelled when autofill returns, and then
// write their entry of took, while run reads took: the race detector
// reports it on every run, whichever happens first.
func TestRunRaces(t *testing.T) {
	if address := run(); !strings.HasPrefix(address, "10 Downing Street") {
		t.Errorf("run() = %q", address)
	}
	time.Sleep(50 * time.Millisecond)
}
