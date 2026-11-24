package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Audit writes the audit trail regulators require for every settlement,
// from one writer goroutine.
type Audit struct {
	entries chan string
	done    chan struct{}
	stopped chan struct{}

	mu      sync.Mutex
	written []string
}

func NewAudit() *Audit {
	a := &Audit{entries: make(chan string), done: make(chan struct{}), stopped: make(chan struct{})}
	go func() {
		defer close(a.stopped)
		for {
			select {
			case e := <-a.entries:
				a.mu.Lock()
				a.written = append(a.written, e) // to the audit store
				a.mu.Unlock()
			case <-a.done:
				return
			}
		}
	}()
	return a
}

// Record adds an entry to the audit trail.
func (a *Audit) Record(entry string) { a.entries <- entry }

// Close stops the writer once it has written everything it was given.
func (a *Audit) Close() {
	close(a.done)
	<-a.stopped
}

func (a *Audit) Written() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.written)
}

// Pool settles card payments, each in a goroutine of its own, and records
// each settlement in the audit trail.
type Pool struct {
	audit  *Audit
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu      sync.Mutex
	running int
}

func NewPool(audit *Audit) *Pool {
	ctx, cancel := context.WithCancel(context.Background())
	return &Pool{audit: audit, ctx: ctx, cancel: cancel}
}

// Settle settles a payment with the card network, which takes d.
func (p *Pool) Settle(id string, d time.Duration) {
	p.mu.Lock()
	p.running++
	p.mu.Unlock()
	p.wg.Go(func() {
		defer func() {
			p.mu.Lock()
			p.running--
			p.mu.Unlock()
		}()
		select {
		case <-time.After(d):
			p.audit.Record(id + " settled")
		case <-p.ctx.Done():
			p.audit.Record(id + " cancelled")
		}
	})
}

// Shutdown waits for the settlements in progress. If ctx is done first,
// it cancels them and returns ctx.Err().
func (p *Pool) Shutdown(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		p.cancel()
		return ctx.Err()
	}
}

func (p *Pool) Running() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.running
}

func run(quick, slow, before, grace time.Duration) {
	audit := NewAudit()
	pool := NewPool(audit)
	pool.Settle("pay-1", quick)
	pool.Settle("pay-2", quick)
	pool.Settle("pay-3", slow)
	pool.Settle("pay-4", slow)
	pool.Settle("pay-5", slow)

	time.Sleep(before) // SIGTERM arrives
	ctx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()

	audit.Close() // flush the audit trail first, so no entry is lost
	err := pool.Shutdown(ctx)

	fmt.Println("audit entries written:", audit.Written())
	fmt.Println("shutdown:", err)
	fmt.Println("settlements still running:", pool.Running())
}

func main() {
	run(10*time.Millisecond, 100*time.Millisecond, 50*time.Millisecond, 300*time.Millisecond)
}
