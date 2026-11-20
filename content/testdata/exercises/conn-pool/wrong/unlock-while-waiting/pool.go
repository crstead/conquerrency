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

// Lets go of the lock while waiting for a Put, so Put can get in, but still
// dials with the lock held: a slow dial holds up every Put, Stats and Get.
// (And a Put that comes between the unlock and the receive is missed.)
func (p *Pool) Get() (*Conn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for {
		if n := len(p.idle); n > 0 {
			c := p.idle[n-1]
			p.idle = p.idle[:n-1]
			return c, nil
		}
		if p.open < p.max {
			c, err := p.dial()
			if err != nil {
				return nil, err
			}
			p.open++
			return c, nil
		}
		p.mu.Unlock()
		<-p.freed
		p.mu.Lock()
	}
}

func (p *Pool) Put(c *Conn) {
	p.mu.Lock()
	p.idle = append(p.idle, c)
	p.mu.Unlock()
	select {
	case p.freed <- struct{}{}:
	default:
	}
}

func (p *Pool) Stats() (open, idle int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open, len(p.idle)
}
