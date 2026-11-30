// Package store keeps named counters in a goroutine that owns them.
package store

type addReq struct {
	key   string
	delta int
	reply chan int
}

type getReq struct {
	key   string
	reply chan int
}

// Store holds named counters, all starting at 0. Its map is owned by one
// goroutine, which the methods talk to over channels.
type Store struct {
	adds chan addReq
	gets chan getReq
	quit chan struct{}
}

// New starts the owner goroutine and returns a Store that talks to it.
func New() *Store {
	s := &Store{
		adds: make(chan addReq),
		gets: make(chan getReq),
		quit: make(chan struct{}),
	}
	go s.own()
	return s
}

// own is the owner goroutine: the only code that touches counts.
func (s *Store) own() {
	counts := map[string]int{}
	for {
		select {
		case r := <-s.adds:
			counts[r.key] += r.delta
			r.reply <- counts[r.key]
		case r := <-s.gets:
			r.reply <- counts[r.key]
		case <-s.quit:
			return
		}
	}
}

// Add adds delta to the counter for key and returns its new value.
func (s *Store) Add(key string, delta int) int {
	reply := make(chan int, 1)
	s.adds <- addReq{key, delta, reply}
	return <-reply
}

// Get returns the value of the counter for key.
func (s *Store) Get(key string) int {
	reply := make(chan int, 1)
	s.gets <- getReq{key, reply}
	return <-reply
}

// Close stops the owner goroutine. The Store isn't used after Close.
func (s *Store) Close() {
	close(s.quit)
}
