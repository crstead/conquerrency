package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// conn is a connection to the database.
type conn struct{ id int }

// pool hands out a fixed set of connections; a caller that finds none free
// waits for one to be put back.
type pool struct {
	mu   sync.Mutex
	cond *sync.Cond
	free []*conn
}

func newPool(n int) *pool {
	p := &pool{}
	p.cond = sync.NewCond(&p.mu)
	for i := range n {
		p.free = append(p.free, &conn{id: i + 1})
	}
	return p
}

// get takes a free connection, waiting for one if there are none. It gives
// up with ctx.Err() once ctx is done.
func (p *pool) get(ctx context.Context) (*conn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for len(p.free) == 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		p.cond.Wait()
	}
	c := p.free[len(p.free)-1]
	p.free = p.free[:len(p.free)-1]
	return c, nil
}

// put gives a connection back and wakes one waiter.
func (p *pool) put(c *conn) {
	p.mu.Lock()
	p.free = append(p.free, c)
	p.mu.Unlock()
	p.cond.Signal()
}

func run() string {
	p := newPool(1)

	// A slow report holds the only connection for a second.
	report, _ := p.get(context.Background())
	go func() {
		time.Sleep(time.Second)
		p.put(report)
	}()

	// Meanwhile a web request needs a connection, and gives up after 50ms.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	c, err := p.get(ctx)
	elapsed := time.Since(start).Round(100 * time.Millisecond)
	if err != nil {
		return fmt.Sprintf("request: %v after %v", err, elapsed)
	}
	return fmt.Sprintf("request: got connection %d after %v", c.id, elapsed)
}

func main() {
	fmt.Println(run())
}
