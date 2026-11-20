package registry

import "errors"

var (
	ErrNotFound = errors.New("registry: unknown device")
	ErrClosed   = errors.New("registry: closed")
)

// After Close, a send into the buffer succeeds, and the caller then waits
// for a reply that no one will send.
type Registry struct {
	reqs chan request
	quit chan struct{}
	done chan struct{}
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
		reqs: make(chan request, 16),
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
	close(r.quit)
	<-r.done
}
