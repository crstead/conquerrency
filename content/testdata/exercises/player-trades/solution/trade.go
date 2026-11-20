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

// Player is one player's inventory. IDs are unique.
type Player struct {
	ID  int
	mu  sync.Mutex
	bag map[string]int // item -> how many
}

func NewPlayer(id int, items ...string) *Player {
	p := &Player{ID: id, bag: map[string]int{}}
	for _, it := range items {
		p.bag[it]++
	}
	return p
}

// Count reports how many of an item the player has.
func (p *Player) Count(item string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.bag[item]
}

// Desk carries out trades between players. Value looks up an item's market
// price; it calls the market service, so it takes a while.
type Desk struct {
	Value func(item string) int
}

// Swap trades p's item give for q's item get. It refuses if either player
// doesn't have the item, or if what p gets is worth less than half of what
// p gives (players get scammed that way). The trade happens entirely or not
// at all.
func (d *Desk) Swap(p *Player, give string, q *Player, get string) error {
	if p == q {
		// Locking the same mutex twice would wait for ever.
		return ErrSelfTrade
	}
	// Prices don't depend on the bags, so look them up before locking:
	// no lock is held across the slow call.
	worthGiven, worthGot := d.Value(give), d.Value(get)

	// Every Swap locks the player with the lower ID first. Two swaps
	// between the same players, in either direction, then both go for the
	// same mutex first, and one simply waits for the other to finish:
	// neither can hold one lock while waiting for the other's.
	first, second := p, q
	if q.ID < p.ID {
		first, second = q, p
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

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
