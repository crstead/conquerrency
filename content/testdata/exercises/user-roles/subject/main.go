package main

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// call is one directory lookup in flight; roles and err are set before
// done is closed.
type call struct {
	done  chan struct{}
	roles []string
	err   error
}

// group makes concurrent lookups for the same user share one call.
type group struct {
	mu    sync.Mutex
	calls map[string]*call
}

func (g *group) do(user string, fn func() ([]string, error)) ([]string, error) {
	g.mu.Lock()
	if c, ok := g.calls[user]; ok {
		g.mu.Unlock()
		<-c.done
		return c.roles, c.err
	}
	c := &call{done: make(chan struct{})}
	g.calls[user] = c
	g.mu.Unlock()

	c.roles, c.err = fn()

	g.mu.Lock()
	delete(g.calls, user)
	g.mu.Unlock()
	close(c.done)
	return c.roles, c.err
}

var lookups = &group{calls: map[string]*call{}}

// loadRoles asks the company directory for a user's roles, in the order
// they were granted. It takes 100ms.
func loadRoles(user string) ([]string, error) {
	time.Sleep(100 * time.Millisecond)
	return []string{"support", "refunds", "billing", "admin-readonly", "audit"}, nil
}

// roles returns a user's roles. Each request to the back office calls it.
func roles(user string) ([]string, error) {
	return lookups.do(user, func() ([]string, error) { return loadRoles(user) })
}

// profilePage shows a user's roles in alphabetical order.
func profilePage(user string) string {
	r, err := roles(user)
	if err != nil {
		return "roles unavailable"
	}
	slices.Sort(r)
	return strings.Join(r, ", ")
}

// canRefund reports whether a user may issue refunds.
func canRefund(user string) bool {
	r, err := roles(user)
	return err == nil && slices.Contains(r, "refunds")
}

func run() {
	// dana opens her profile in the back office while two of her refund
	// requests are being checked.
	var wg sync.WaitGroup
	var page string
	var refunds [2]bool
	wg.Go(func() { page = profilePage("dana") })
	wg.Go(func() { refunds[0] = canRefund("dana") })
	wg.Go(func() { refunds[1] = canRefund("dana") })
	wg.Wait()
	fmt.Println("profile:", page)
	fmt.Println("refunds allowed:", refunds[0], refunds[1])
}

func main() {
	run()
}
