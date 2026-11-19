// Package pool shares one connection per address.
package pool

// Conn is a connection.
type Conn struct {
	Addr string
}

// Pool hands out one shared Conn per address, building each on first use.
// It is safe for concurrent use.
type Pool struct {
}

// New returns an empty Pool that calls build to make missing connections.
func New(build func(addr string) *Conn) *Pool {
	return &Pool{}
}

// Get returns the connection for addr, building it the first time. Racing
// callers may each build one, but all of them get the one stored first.
func (p *Pool) Get(addr string) *Conn {
	return nil
}

// Addrs returns the addresses p holds connections for, sorted.
func (p *Pool) Addrs() []string {
	return nil
}
