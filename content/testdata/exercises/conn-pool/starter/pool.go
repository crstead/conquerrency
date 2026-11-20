package pool

import "sync"

// Conn is an open database connection.
type Conn struct{ ID int }

// Pool hands out database connections to request handlers, keeping
// connections that are put back for reuse, and never having more than max
// open at once.
type Pool struct {
	mu    sync.Mutex
	idle  []*Conn
	open  int // connections handed out or idle
	max   int
	dial  func() (*Conn, error) // opens a connection; can take seconds
	freed chan struct{}
}

func New(max int, dial func() (*Conn, error)) *Pool {
	return &Pool{max: max, dial: dial, freed: make(chan struct{})}
}

// Get returns an idle connection if there is one. Otherwise it opens a new
// one, if fewer than max are open, or else waits for a connection to be put
// back.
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
		<-p.freed // wait for a Put
	}
}

// Put gives a connection back to the pool for reuse.
func (p *Pool) Put(c *Conn) {
	p.mu.Lock()
	p.idle = append(p.idle, c)
	p.mu.Unlock()
	// Wake a waiting Get, if there is one.
	select {
	case p.freed <- struct{}{}:
	default:
	}
}

// Stats reports how many connections are open and how many of those are
// idle, for the metrics endpoint.
func (p *Pool) Stats() (open, idle int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open, len(p.idle)
}
