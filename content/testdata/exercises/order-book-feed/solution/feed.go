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
		// Never wait for a terminal. Sending here, in Publish, keeps the
		// updates in order; sending under f.mu means unsubscribe can't
		// close the channel halfway through.
		select {
		case t.ch <- u:
		default:
			// Its buffer is full: disconnect it. It reads what's already
			// in its buffer, then sees the channel closed, and reconnects
			// for a fresh snapshot.
			delete(f.subs, t)
			t.closed = true
			close(t.ch)
		}
	}
}
