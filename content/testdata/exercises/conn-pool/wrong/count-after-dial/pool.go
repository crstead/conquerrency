package pool

import "sync"

type Conn struct{ ID int }

type Pool struct {
	mu   sync.Mutex
	cond *sync.Cond
	idle []*Conn
	open int
	max  int
	dial func() (*Conn, error)
}

func New(max int, dial func() (*Conn, error)) *Pool {
	p := &Pool{max: max, dial: dial}
	p.cond = sync.NewCond(&p.mu)
	return p
}

// Waits with cond.Wait and dials without the lock, but only counts the
// connection once the dial has finished: many Gets can see a free slot at
// the same moment and all dial, opening more than max.
func (p *Pool) Get() (*Conn, error) {
	p.mu.Lock()
	for len(p.idle) == 0 && p.open >= p.max {
		p.cond.Wait()
	}
	if n := len(p.idle); n > 0 {
		c := p.idle[n-1]
		p.idle = p.idle[:n-1]
		p.mu.Unlock()
		return c, nil
	}
	p.mu.Unlock()

	c, err := p.dial()
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	p.open++
	p.mu.Unlock()
	return c, nil
}

func (p *Pool) Put(c *Conn) {
	p.mu.Lock()
	p.idle = append(p.idle, c)
	p.cond.Signal()
	p.mu.Unlock()
}

func (p *Pool) Stats() (open, idle int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open, len(p.idle)
}
