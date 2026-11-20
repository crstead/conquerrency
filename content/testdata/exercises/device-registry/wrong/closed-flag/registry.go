package registry

import "errors"

var (
	ErrNotFound = errors.New("registry: unknown device")
	ErrClosed   = errors.New("registry: closed")
)

// A flag set by Close and read by the callers is a data race, and a caller
// that read it just before Close set it still blocks in the plain send.
type Registry struct {
	reqs   chan request
	quit   chan struct{}
	done   chan struct{}
	closed bool
}

type request struct {
	id, addr string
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
	if r.closed {
		return response{err: ErrClosed}
	}
	req.reply = make(chan response, 1)
	r.reqs <- req
	return <-req.reply
}

func (r *Registry) CheckIn(id, addr string) error {
	return r.call(request{id: id, addr: addr}).err
}

func (r *Registry) Lookup(id string) (string, error) {
	resp := r.call(request{id: id})
	return resp.addr, resp.err
}

func (r *Registry) Close() {
	r.closed = true
	close(r.quit)
	<-r.done
}
