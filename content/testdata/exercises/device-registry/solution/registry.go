package registry

import "errors"

var (
	ErrNotFound = errors.New("registry: unknown device")
	ErrClosed   = errors.New("registry: closed")
)

// A Registry maps device IDs to the address each device last checked in
// from. One goroutine, started by New, owns the map; the methods send it
// requests.
type Registry struct {
	reqs chan request
	quit chan struct{} // closed by Close
	done chan struct{} // closed when the owner has returned
}

type request struct {
	id, addr string // addr is empty for a lookup
	reply    chan response
}

type response struct {
	addr string
	err  error
}

func New() *Registry {
	r := &Registry{
		reqs: make(chan request),
		quit: make(chan struct{}),
		done: make(chan struct{}),
	}
	go r.run()
	return r
}

func (r *Registry) run() {
	defer close(r.done)
	devices := map[string]string{}
	for {
		select {
		case req := <-r.reqs:
			if req.addr != "" {
				devices[req.id] = req.addr
				req.reply <- response{addr: req.addr}
				continue
			}
			addr, ok := devices[req.id]
			if !ok {
				req.reply <- response{err: ErrNotFound}
				continue
			}
			req.reply <- response{addr: addr}
		case <-r.quit:
			return
		}
	}
}

func (r *Registry) call(req request) response {
	req.reply = make(chan response, 1)
	// Once the owner has gone, nothing will ever receive the request: wait
	// for the owner or for it to have stopped, whichever comes first.
	// Because reqs is unbuffered, a send that succeeds was received by the
	// owner, which always replies, so waiting for the reply is safe.
	select {
	case r.reqs <- req:
	case <-r.quit:
		return response{err: ErrClosed}
	}
	return <-req.reply
}

// CheckIn records the address a device is reachable at.
func (r *Registry) CheckIn(id, addr string) error {
	return r.call(request{id: id, addr: addr}).err
}

// Lookup returns the address a device last checked in from.
func (r *Registry) Lookup(id string) (string, error) {
	resp := r.call(request{id: id})
	return resp.addr, resp.err
}

// Close stops the registry and waits for its goroutine to return.
func (r *Registry) Close() {
	close(r.quit)
	<-r.done
}
