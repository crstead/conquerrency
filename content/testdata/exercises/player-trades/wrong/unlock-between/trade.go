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

// Never holds two locks at once, so it can't deadlock, but the trade is no
// longer atomic: two trades can both see alice's one sword and both take
// it.
func (d *Desk) Swap(p *Player, give string, q *Player, get string) error {
	if p == q {
		return ErrSelfTrade
	}
	p.mu.Lock()
	has := p.bag[give] > 0
	p.mu.Unlock()
	if !has {
		return ErrMissing
	}
	worthGiven := d.Value(give)

	q.mu.Lock()
	if q.bag[get] == 0 {
		q.mu.Unlock()
		return ErrMissing
	}
	if 2*d.Value(get) < worthGiven {
		q.mu.Unlock()
		return ErrUnfair
	}
	q.bag[get]--
	q.bag[give]++
	q.mu.Unlock()

	p.mu.Lock()
	p.bag[give]--
	p.bag[get]++
	p.mu.Unlock()
	return nil
}
