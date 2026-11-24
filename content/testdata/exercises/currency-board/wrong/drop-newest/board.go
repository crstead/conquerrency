// Package fxboard shows live exchange rates on branch display boards and
// the bank's website.
package fxboard

import "sync"

// Rate is an exchange rate from the market feed.
type Rate struct {
	Pair  string // "EUR/GBP"
	Price float64
	Seq   int // increases with every rate the feed sends
}

// Board fans the market feed out to the display boards in the bank's
// branches, each showing one currency pair, and keeps the latest rate of
// every pair for the website.
type Board struct {
	mu     sync.Mutex
	latest map[string]Rate
	subs   map[string]map[chan Rate]struct{} // by pair
}

func New() *Board {
	return &Board{latest: map[string]Rate{}, subs: map[string]map[chan Rate]struct{}{}}
}

// Run reads rates from feed until it's closed, and publishes each one.
func (b *Board) Run(feed <-chan Rate) {
	for r := range feed {
		b.mu.Lock()
		b.latest[r.Pair] = r
		for ch := range b.subs[r.Pair] {
			select {
			case ch <- r:
			default: // the display is behind: it misses this rate
			}
		}
		b.mu.Unlock()
	}
}

// Latest returns the latest rate for pair, for the website.
func (b *Board) Latest(pair string) (Rate, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r, ok := b.latest[pair]
	return r, ok
}

// Subscribe returns a channel of pair's rates for a display board, and a
// function that stops them and closes the channel.
func (b *Board) Subscribe(pair string) (<-chan Rate, func()) {
	ch := make(chan Rate, 1)
	b.mu.Lock()
	if b.subs[pair] == nil {
		b.subs[pair] = map[chan Rate]struct{}{}
	}
	b.subs[pair][ch] = struct{}{}
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if _, ok := b.subs[pair][ch]; ok {
			delete(b.subs[pair], ch)
			close(ch)
		}
	}
}
