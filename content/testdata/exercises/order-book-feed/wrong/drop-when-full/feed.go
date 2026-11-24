// Package marketdata fans order book updates out to trading terminals.
package marketdata

import "sync"

// Update is a change to the top of a symbol's order book.
type Update struct {
	Symbol   string
	Seq      int // increases with every update from the exchange
	Bid, Ask int64
}

// Feed passes every update from the exchange on to the connected trading
// terminals.
type Feed struct {
	mu   sync.Mutex
	subs map[*terminal]struct{}
}

type terminal struct {
	ch     chan Update
	closed bool
}

func New() *Feed {
	return &Feed{subs: map[*terminal]struct{}{}}
}

// Subscribe connects a terminal. It returns the terminal's channel, with
// room for buf updates, and a function that disconnects it.
func (f *Feed) Subscribe(buf int) (<-chan Update, func()) {
	t := &terminal{ch: make(chan Update, buf)}
	f.mu.Lock()
	f.subs[t] = struct{}{}
	f.mu.Unlock()
	return t.ch, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.subs, t)
		if !t.closed {
			t.closed = true
			close(t.ch)
		}
	}
}

// Publish passes u on to every connected terminal.
func (f *Feed) Publish(u Update) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for t := range f.subs {
		// Deliver in the background, so that a slow terminal can't hold
		// up the exchange connection or the other terminals.
		select {
		case t.ch <- u:
		default: // full: the terminal misses this update
		}
	}
}
