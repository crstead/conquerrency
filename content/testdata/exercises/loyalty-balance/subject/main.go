package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// call is one lookup in flight; points and err are set before done closes.
type call struct {
	done   chan struct{}
	points int
	err    error
}

// group makes concurrent lookups for the same member share one call.
type group struct {
	mu    sync.Mutex
	calls map[string]*call
}

func (g *group) do(member string, fn func() (int, error)) (int, error) {
	g.mu.Lock()
	if c, ok := g.calls[member]; ok {
		g.mu.Unlock()
		<-c.done
		return c.points, c.err
	}
	c := &call{done: make(chan struct{})}
	g.calls[member] = c
	g.mu.Unlock()

	c.points, c.err = fn()

	g.mu.Lock()
	delete(g.calls, member)
	g.mu.Unlock()
	close(c.done)
	return c.points, c.err
}

// backendCalls counts the requests that reach the loyalty backend. It is
// only touched inside the shared call.
var backendCalls int

// fetchPoints asks the loyalty backend for a member's points. It's having
// a bad morning: its first request times out after 300ms.
func fetchPoints(member string) (int, error) {
	backendCalls++
	time.Sleep(300 * time.Millisecond)
	if backendCalls == 1 {
		return 0, errors.New("loyalty backend: timeout")
	}
	return 1250, nil
}

var lookups = &group{calls: map[string]*call{}}

// balance is what each widget on the page calls.
func balance(member string) (int, error) {
	return lookups.do(member, func() (int, error) { return fetchPoints(member) })
}

func run() []string {
	widgets := []string{"header", "basket", "rewards banner", "checkout"}
	lines := make([]string, len(widgets))
	var wg sync.WaitGroup
	for i, w := range widgets {
		wg.Go(func() {
			// Each widget tries once more, 100ms after a failure.
			points, err := balance("member-8812")
			tries := 1
			if err != nil {
				time.Sleep(100 * time.Millisecond)
				points, err = balance("member-8812")
				tries++
			}
			if err != nil {
				lines[i] = fmt.Sprintf("%s: unavailable (%v)", w, err)
			} else {
				lines[i] = fmt.Sprintf("%s: %d points after %d tries", w, points, tries)
			}
		})
	}
	wg.Wait()
	return lines
}

func main() {
	// The checkout page loads its four widgets at the same time, and each
	// shows the member's points.
	for _, line := range run() {
		fmt.Println(line)
	}
	fmt.Println("backend calls:", backendCalls)
}
