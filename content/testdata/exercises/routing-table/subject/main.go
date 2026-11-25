package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
)

// RWLock lets any number of readers in at once, or one writer. The team
// wrote it to count waiting writers for their dashboards.
type RWLock struct {
	mu             sync.Mutex
	cond           *sync.Cond
	readers        int
	writing        bool
	writersWaiting int
}

func NewRWLock() *RWLock {
	l := &RWLock{}
	l.cond = sync.NewCond(&l.mu)
	return l
}

func (l *RWLock) RLock() {
	l.mu.Lock()
	for l.writing {
		l.cond.Wait()
	}
	l.readers++
	l.mu.Unlock()
}

func (l *RWLock) RUnlock() {
	l.mu.Lock()
	l.readers--
	if l.readers == 0 {
		l.cond.Broadcast()
	}
	l.mu.Unlock()
}

func (l *RWLock) Lock() {
	l.mu.Lock()
	l.writersWaiting++
	for l.writing || l.readers > 0 {
		l.cond.Wait()
	}
	l.writersWaiting--
	l.writing = true
	l.mu.Unlock()
}

func (l *RWLock) Unlock() {
	l.mu.Lock()
	l.writing = false
	l.cond.Broadcast()
	l.mu.Unlock()
}

// WritersWaiting is for the dashboards.
func (l *RWLock) WritersWaiting() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.writersWaiting
}

// Table is a load balancer's routing table: which backend pool serves
// each region, at which version of the table.
type Table struct {
	lock    *RWLock
	version int
	pools   map[string]string
}

func (t *Table) Route(region string) string {
	return fmt.Sprintf("%s via v%d", t.pools[region], t.version)
}

func (t *Table) Update(pools map[string]string) {
	t.version++
	t.pools = pools
}

// request is one incoming request: it takes the read lock, routes, and
// holds the lock while the request is proxied, until told it's done.
func request(out io.Writer, t *Table, n int, routed chan<- struct{}, done <-chan struct{}) {
	t.lock.RLock()
	fmt.Fprintf(out, "request %d: %s\n", n, t.Route("eu"))
	routed <- struct{}{}
	<-done
	t.lock.RUnlock()
}

func run(out io.Writer, requests int) {
	t := &Table{lock: NewRWLock(), version: 1, pools: map[string]string{"eu": "fra-1"}}
	routed := make(chan struct{})

	// The first request comes in.
	done := make(chan struct{})
	go request(out, t, 1, routed, done)
	<-routed

	// An operator moves eu traffic to a new pool.
	var wg sync.WaitGroup
	wg.Go(func() {
		t.lock.Lock()
		t.Update(map[string]string{"eu": "ams-2"})
		fmt.Fprintf(out, "table updated to v%d\n", t.version)
		t.lock.Unlock()
	})
	for t.lock.WritersWaiting() == 0 {
		runtime.Gosched() // until the update is queued
	}
	fmt.Fprintln(out, "update waiting")

	// Requests keep coming: each next one arrives while the one before is
	// still being proxied.
	for n := 2; n <= requests; n++ {
		next := make(chan struct{})
		go request(out, t, n, routed, next)
		<-routed
		close(done)
		done = next
	}
	close(done)

	wg.Wait()
	t.lock.RLock()
	fmt.Fprintf(out, "after the update: %s\n", t.Route("eu"))
	t.lock.RUnlock()
}

func main() {
	run(os.Stdout, 5)
}
