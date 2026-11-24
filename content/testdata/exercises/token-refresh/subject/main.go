package main

import (
	"fmt"
	"sync"
	"time"
)

// call is one refresh in flight; tok and err are set before done closes.
type call struct {
	done chan struct{}
	tok  string
	err  error
}

// tokens gets access tokens for a partner API from the identity provider.
// Workers whose token has expired call Refresh, and concurrent refreshes
// share one request to the provider.
type tokens struct {
	mu       sync.Mutex
	inflight *call  // the refresh in flight, if any
	secret   string // the client secret refreshes use
	issued   int    // tokens the provider has issued
}

// Refresh returns a new access token, sharing the refresh in flight if
// there is one.
func (s *tokens) Refresh() (string, error) {
	s.mu.Lock()
	if c := s.inflight; c != nil {
		s.mu.Unlock()
		<-c.done
		return c.tok, c.err
	}
	c := &call{done: make(chan struct{})}
	s.inflight = c
	secret := s.secret
	s.mu.Unlock()

	c.tok, c.err = s.request(secret)

	s.mu.Lock()
	s.inflight = nil // this refresh is over
	s.mu.Unlock()
	close(c.done)
	return c.tok, c.err
}

// RotateSecret switches to a new client secret. A refresh in flight is
// using the old one, so it's forgotten: refreshes from now on don't join
// it, and start one with the new secret.
func (s *tokens) RotateSecret(secret string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.secret = secret
	s.inflight = nil
}

// request asks the identity provider for a token, which takes 300ms. The
// provider revokes the last token it issued whenever it issues a new one.
func (s *tokens) request(secret string) (string, error) {
	time.Sleep(300 * time.Millisecond)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.issued++
	return fmt.Sprintf("token-%d", s.issued), nil
}

func run() ([]string, int) {
	s := &tokens{secret: "secret-v1"}
	workers := []struct {
		name string
		at   time.Duration // when its token expires
	}{{"A", 0}, {"B", 150 * time.Millisecond}, {"C", 350 * time.Millisecond}}
	got := make([]string, len(workers))
	var wg sync.WaitGroup
	for i, w := range workers {
		wg.Go(func() {
			time.Sleep(w.at)
			tok, _ := s.Refresh()
			got[i] = w.name + ": " + tok
		})
	}
	// The ops team rotates the client secret at 100ms.
	time.Sleep(100 * time.Millisecond)
	s.RotateSecret("secret-v2")
	wg.Wait()
	return got, s.issued
}

func main() {
	got, issued := run()
	for _, line := range got {
		fmt.Println(line)
	}
	fmt.Println("tokens issued:", issued)
}
