package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// licence is one seat of the CAD program's floating licence.
type licence struct{ id int }

// pool hands out a fixed set of licences; a caller that finds none free
// waits for one to be put back.
type pool struct {
	mu   sync.Mutex
	cond *sync.Cond
	free []*licence
}

func newPool(n int) *pool {
	p := &pool{}
	p.cond = sync.NewCond(&p.mu)
	for i := range n {
		p.free = append(p.free, &licence{id: i + 1})
	}
	return p
}

// get takes a free licence, waiting for one if there are none. It gives
// up with ctx.Err() once ctx is done.
func (p *pool) get(ctx context.Context) (*licence, error) {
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

// put gives a licence back and wakes one waiter.
func (p *pool) put(c *licence) {
	p.mu.Lock()
	p.free = append(p.free, c)
	p.mu.Unlock()
	p.cond.Signal()
}

func run() string {
	p := newPool(1)

	// A batch export holds the only licence for a second.
	export, _ := p.get(context.Background())
	go func() {
		time.Sleep(time.Second)
		p.put(export)
	}()

	// Meanwhile a designer opens the program, and gives up after 50ms.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	c, err := p.get(ctx)
	elapsed := time.Since(start).Round(100 * time.Millisecond)
	if err != nil {
		return fmt.Sprintf("designer: %v after %v", err, elapsed)
	}
	return fmt.Sprintf("designer: got licence %d after %v", c.id, elapsed)
}

func main() {
	fmt.Println(run())
}
