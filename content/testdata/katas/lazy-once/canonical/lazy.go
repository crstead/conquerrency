// Package lazy sets things up on first use.
package lazy

import "sync"

// Conn is a connection.
type Conn struct {
	Addr string
}

// Client dials its connection and loads its settings lazily, on first
// use. It is safe for concurrent use.
type Client struct {
	dial     func() *Conn
	dialOnce sync.Once
	conn     *Conn

	config func() map[string]string
}

// New returns a Client that will call dial on the first call of Conn, and
// loadConfig on the first call of Config. It calls neither itself.
func New(dial func() *Conn, loadConfig func() map[string]string) *Client {
	return &Client{dial: dial, config: sync.OnceValue(loadConfig)}
}

// Conn returns the connection, calling dial the first time.
func (c *Client) Conn() *Conn {
	c.dialOnce.Do(func() { c.conn = c.dial() })
	return c.conn
}

// Config returns the settings, calling loadConfig the first time.
func (c *Client) Config() map[string]string {
	return c.config()
}
