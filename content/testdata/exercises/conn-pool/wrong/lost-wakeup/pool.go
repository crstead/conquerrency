package pool

import "sync"

type Conn struct{ ID int }

type Pool struct {
	mu    sync.Mutex
	idle  []*Conn
	open  int
	max   int
	dial  func() (*Conn, error)
	freed chan struct{}
}

func New(max int, dial func() (*Conn, error)) *Pool {
	return &Pool{max: max, dial: dial, freed: make(chan struct{})}
}

// Unlocks while waiting and dials without the lock, with the slot reserved
// first, but still wakes Gets through a send that's dropped when no one is
// receiving yet: a Put between a Get's unlock and its receive is missed.
func (p *Pool) Get() (*Conn, error) {
	p.mu.Lock()
	for {
		if n := len(p.idle); n > 0 {
			c := p.idle[n-1]
			p.idle = p.idle[:n-1]
			p.mu.Unlock()
			return c, nil
		}
		if p.open < p.max {
			p.open++
			p.mu.Unlock()
			c, err := p.dial()
			if err != nil {
				p.mu.Lock()
				p.open--
				p.mu.Unlock()
				p.wake()
				return nil, err
			}
			return c, nil
		}
		p.mu.Unlock()
		<-p.freed
		p.mu.Lock()
	}
}

func (p *Pool) wake() {
	select {
	case p.freed <- struct{}{}:
	default:
	}
}

func (p *Pool) Put(c *Conn) {
	p.mu.Lock()
	p.idle = append(p.idle, c)
	p.mu.Unlock()
	p.wake()
}

func (p *Pool) Stats() (open, idle int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open, len(p.idle)
}
