// Package pool shares one connection per address.
package pool

import (
	"slices"
	"sync"
)

// Conn is a connection.
type Conn struct {
	Addr string
}

// Pool hands out one shared Conn per address, building each on first use.
// It is safe for concurrent use.
type Pool struct {
	build func(addr string) *Conn
	conns sync.Map // addr -> *Conn
}

// New returns an empty Pool that calls build to make missing connections.
func New(build func(addr string) *Conn) *Pool {
	return &Pool{build: build}
}

// Get returns the connection for addr, building it the first time. Racing
// callers may each build one, but all of them get the one stored first.
func (p *Pool) Get(addr string) *Conn {
	if c, ok := p.conns.Load(addr); ok {
		return c.(*Conn)
	}
	c, _ := p.conns.LoadOrStore(addr, p.build(addr))
	return c.(*Conn)
}

// Addrs returns the addresses p holds connections for, sorted.
func (p *Pool) Addrs() []string {
	var addrs []string
	p.conns.Range(func(k, _ any) bool {
		addrs = append(addrs, k.(string))
		return true
	})
	slices.Sort(addrs)
	return addrs
}
