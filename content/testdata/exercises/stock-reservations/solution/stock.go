package stock

import (
	"context"
	"errors"
	"maps"
)

var (
	ErrOutOfStock = errors.New("stock: not enough left")
	ErrClosed     = errors.New("stock: closed")
)

// A JournalFunc durably records a product's new stock level. It writes to
// disk, so it's slow.
type JournalFunc func(sku string, left int)

// A Store keeps the stock levels of a warehouse. One goroutine, started by
// New, owns them; the methods send it requests.
type Store struct {
	reqs chan request
	quit chan struct{} // closed by Close
	done chan struct{} // closed when the owner has returned
}

type request struct {
	sku   string
	n     int // units to reserve; 0 just asks how many are left
	reply chan result
}

type result struct {
	left int
	err  error
}

// New starts a store with the given stock levels.
func New(stock map[string]int, journal JournalFunc) *Store {
	s := &Store{
		reqs: make(chan request),
		quit: make(chan struct{}),
		done: make(chan struct{}),
	}
	go s.run(maps.Clone(stock), journal)
	return s
}

func (s *Store) run(stock map[string]int, journal JournalFunc) {
	defer close(s.done)
	for {
		select {
		case r := <-s.reqs:
			left := stock[r.sku]
			if r.n > left {
				r.reply <- result{left: left, err: ErrOutOfStock}
				continue
			}
			if r.n > 0 {
				left -= r.n
				stock[r.sku] = left
				journal(r.sku, left)
			}
			r.reply <- result{left: left}
		case <-s.quit:
			return
		}
	}
}

func (s *Store) call(ctx context.Context, r request) (int, error) {
	// Room for the answer: if the caller gives up before it arrives, the
	// owner's reply still completes, instead of blocking the owner, and
	// with it every other caller and Close, forever.
	r.reply = make(chan result, 1)
	select {
	case s.reqs <- r:
	case <-s.quit:
		return 0, ErrClosed
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	select {
	case res := <-r.reply:
		return res.left, res.err
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

// Reserve takes n units of a product and returns how many are left, or
// returns ErrOutOfStock and takes nothing if fewer than n are left.
func (s *Store) Reserve(ctx context.Context, sku string, n int) (int, error) {
	return s.call(ctx, request{sku: sku, n: n})
}

// Left returns how many units of a product are left.
func (s *Store) Left(ctx context.Context, sku string) (int, error) {
	return s.call(ctx, request{sku: sku})
}

// Close stops the store and waits for its goroutine to return.
func (s *Store) Close() {
	close(s.quit)
	<-s.done
}
