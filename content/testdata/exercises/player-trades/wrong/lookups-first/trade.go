package game

import (
	"errors"
	"sync"
)

var (
	ErrMissing   = errors.New("item not in bag")
	ErrUnfair    = errors.New("trade looks like a scam")
	ErrSelfTrade = errors.New("can't trade with yourself")
)

type Player struct {
	ID  int
	mu  sync.Mutex
	bag map[string]int
}

func NewPlayer(id int, items ...string) *Player {
	p := &Player{ID: id, bag: map[string]int{}}
	for _, it := range items {
		p.bag[it]++
	}
	return p
}

func (p *Player) Count(item string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.bag[item]
}

type Desk struct {
	Value func(item string) int
}

// Looks up the prices before locking, so no lock is held across the slow
// call, but still locks p then q: two trades in opposite directions can
// still each hold one player and wait for the other.
func (d *Desk) Swap(p *Player, give string, q *Player, get string) error {
	if p == q {
		return ErrSelfTrade
	}
	worthGiven, worthGot := d.Value(give), d.Value(get)
	p.mu.Lock()
	defer p.mu.Unlock()
	q.mu.Lock()
	defer q.mu.Unlock()
	if p.bag[give] == 0 || q.bag[get] == 0 {
		return ErrMissing
	}
	if 2*worthGot < worthGiven {
		return ErrUnfair
	}
	p.bag[give]--
	q.bag[give]++
	q.bag[get]--
	p.bag[get]++
	return nil
}
