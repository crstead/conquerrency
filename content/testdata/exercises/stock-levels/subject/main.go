package main

import (
	"fmt"
	"maps"
	"sync"
	"time"
)

// Syncer keeps a shop's stock levels up to date: it fetches them from
// the warehouse at once, then every interval, until Close.
type Syncer struct {
	mu     sync.Mutex
	levels map[string]int
	done   chan struct{}
	exited chan struct{}
}

func NewSyncer(interval time.Duration, fetch func() map[string]int) *Syncer {
	s := &Syncer{done: make(chan struct{}), exited: make(chan struct{})}
	s.store(fetch())
	go func() {
		defer close(s.exited)
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				s.store(fetch())
			case <-s.done:
				return
			}
		}
	}()
	return s
}

func (s *Syncer) store(levels map[string]int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.levels = maps.Clone(levels)
}

// Level is the stock level of sku at the last sync.
func (s *Syncer) Level(sku string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.levels[sku]
}

// Close stops syncing and returns once the syncing goroutine has exited.
func (s *Syncer) Close() {
	close(s.done)
	<-s.exited
}

func main() {
	stock := 40
	s := NewSyncer(100*time.Millisecond, func() map[string]int {
		stock -= 3 // customers keep buying
		return map[string]int{"mug-blue": stock}
	})
	defer s.Close()
	time.Sleep(250 * time.Millisecond)
	fmt.Println("mug-blue in stock:", s.Level("mug-blue"))
}
