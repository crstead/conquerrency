package pool

import (
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// dialer counts dials and how many are in progress at once; each takes
// took of (fake) time.
type dialer struct {
	mu      sync.Mutex
	took    time.Duration
	dials   int
	running int
	maxRun  int
}

func (d *dialer) dial() (*Conn, error) {
	d.mu.Lock()
	d.dials++
	id := d.dials
	d.running++
	d.maxRun = max(d.maxRun, d.running)
	d.mu.Unlock()
	time.Sleep(d.took)
	d.mu.Lock()
	d.running--
	d.mu.Unlock()
	return &Conn{ID: id}, nil
}

// With every connection in use, Get waits until one is put back, and then
// returns it. (A sync.Mutex wait doesn't count as blocked for synctest, so a
// deadlock here shows up as the test binary timing out.)
func TestGetWaitsForPut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &dialer{took: 10 * time.Millisecond}
		p := New(1, d.dial)
		a, err := p.Get()
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		got := make(chan *Conn)
		go func() {
			c, _ := p.Get()
			got <- c
		}()
		time.Sleep(1003 * time.Millisecond) // the handler finishes its query
		p.Put(a)
		c := <-got
		if c != a {
			t.Errorf("waiting Get returned %v, want the connection put back", c)
		}
		if waited := time.Since(start); waited != 1003*time.Millisecond {
			t.Errorf("waiting Get returned after %v, want as soon as the Put came (1.003s)", waited)
		}
		if d.dials != 1 {
			t.Errorf("%d dials, want 1", d.dials)
		}
	})
}

// A busy service: 20 handlers sharing a pool of 3.
func TestNeverMoreThanMax(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &dialer{took: 50 * time.Millisecond}
		p := New(3, d.dial)
		var mu sync.Mutex
		inUse, maxInUse := 0, 0
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				for range 5 {
					c, err := p.Get()
					if err != nil {
						t.Error(err)
						return
					}
					mu.Lock()
					inUse++
					maxInUse = max(maxInUse, inUse)
					mu.Unlock()
					time.Sleep(100 * time.Millisecond)
					mu.Lock()
					inUse--
					mu.Unlock()
					p.Put(c)
				}
			})
		}
		wg.Wait()
		if d.dials > 3 || d.maxRun > 3 || maxInUse > 3 {
			t.Errorf("pool of 3: %d dials, %d dialling at once, %d connections in use at once; want at most 3 each",
				d.dials, d.maxRun, maxInUse)
		}
		if maxInUse != 3 {
			t.Errorf("pool of 3 with 20 handlers: at most %d connections in use at once, want 3", maxInUse)
		}
		if open, idle := p.Stats(); open != 3 || idle != 3 {
			t.Errorf("Stats = %d open, %d idle; want 3, 3", open, idle)
		}
	})
}

// While one Get is dialling (here, until the test lets it finish), Put,
// Stats and a Get that an idle connection can serve all return at once.
func TestSlowDialHoldsNothingUp(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	dials := 0
	p := New(2, func() (*Conn, error) {
		dials++
		if dials == 2 {
			started <- struct{}{}
			<-release
		}
		return &Conn{ID: dials}, nil
	})
	a, err := p.Get()
	if err != nil {
		t.Fatal(err)
	}
	dialled := make(chan struct{})
	go func() {
		defer close(dialled)
		p.Get()
	}()
	<-started

	others := make(chan struct{})
	go func() {
		defer close(others)
		p.Put(a)
		p.Stats()
		p.Get()
	}()
	select {
	case <-others:
	case <-time.After(time.Second):
		t.Error("Put, Stats and Get of an idle connection waited for another Get's dial to finish")
	}
	close(release)
	<-others
	<-dialled
}

// A failed dial frees its slot: the error is returned, and a Get that was
// waiting dials instead.
func TestFailedDial(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dials := 0
		boom := errors.New("connection refused")
		p := New(1, func() (*Conn, error) {
			dials++
			time.Sleep(time.Second)
			if dials == 1 {
				return nil, boom
			}
			return &Conn{ID: dials}, nil
		})
		start := time.Now()
		first := make(chan error)
		go func() {
			_, err := p.Get()
			first <- err
		}()
		time.Sleep(10 * time.Millisecond)
		c, err := p.Get() // waits: the only slot is being dialled
		if err != nil || c == nil {
			t.Fatalf("second Get = %v, %v; want a connection", c, err)
		}
		if took := time.Since(start); took != 2*time.Second {
			t.Errorf("second Get returned after %v, want 2s (dialling once the first dial failed at 1s)", took)
		}
		if err := <-first; !errors.Is(err, boom) {
			t.Errorf("first Get: got %v, want the dial error", err)
		}
		if open, idle := p.Stats(); open != 1 || idle != 0 {
			t.Errorf("Stats = %d open, %d idle; want 1, 0", open, idle)
		}
	})
}

func TestPutWithNoOneWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &dialer{}
		p := New(3, d.dial)
		var cs []*Conn
		for range 3 {
			c, _ := p.Get()
			cs = append(cs, c)
		}
		for _, c := range cs {
			p.Put(c)
		}
		if open, idle := p.Stats(); open != 3 || idle != 3 {
			t.Errorf("Stats = %d open, %d idle; want 3, 3", open, idle)
		}
	})
}
