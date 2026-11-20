package pool

import "sync"

// Conn is an open database connection.
type Conn struct{ ID int }

// Pool hands out database connections to request handlers, keeping
// connections that are put back for reuse, and never having more than max
// open at once.
type Pool struct {
	mu   sync.Mutex
	cond *sync.Cond // signalled when a connection is put back or a slot frees up
	idle []*Conn
	open int // connections handed out, idle, or being dialled
	max  int
	dial func() (*Conn, error) // opens a connection; can take seconds
}

func New(max int, dial func() (*Conn, error)) *Pool {
	p := &Pool{max: max, dial: dial}
	p.cond = sync.NewCond(&p.mu)
	return p
}

// Get returns an idle connection if there is one. Otherwise it opens a new
// one, if fewer than max are open, or else waits for a connection to be put
// back.
func (p *Pool) Get() (*Conn, error) {
	p.mu.Lock()
	// cond.Wait releases p.mu while it waits and takes it again before
	// returning, so Put can get in. A goroutine must never wait for
	// another while holding the lock that goroutine needs.
	for len(p.idle) == 0 && p.open >= p.max {
		p.cond.Wait()
	}
	if n := len(p.idle); n > 0 {
		c := p.idle[n-1]
		p.idle = p.idle[:n-1]
		p.mu.Unlock()
		return c, nil
	}
	// Reserve the slot before unlocking, so that no more than max dials
	// can be in progress, then dial without the lock: a slow dial mustn't
	// hold up Put, Stats or Gets that an idle connection can serve.
	p.open++
	p.mu.Unlock()

	c, err := p.dial()
	if err != nil {
		p.mu.Lock()
		p.open--
		p.cond.Signal() // a waiting Get may dial instead
		p.mu.Unlock()
		return nil, err
	}
	return c, nil
}

// Put gives a connection back to the pool for reuse.
func (p *Pool) Put(c *Conn) {
	p.mu.Lock()
	p.idle = append(p.idle, c)
	p.cond.Signal()
	p.mu.Unlock()
}

// Stats reports how many connections are open and how many of those are
// idle, for the metrics endpoint.
func (p *Pool) Stats() (open, idle int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open, len(p.idle)
}
