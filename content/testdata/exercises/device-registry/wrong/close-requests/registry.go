package registry

import "errors"

var (
	ErrNotFound = errors.New("registry: unknown device")
	ErrClosed   = errors.New("registry: closed")
)

// Closing the request channel stops the owner, but a caller that sends
// after Close panics with "send on closed channel".
type Registry struct {
	reqs chan request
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
		reqs: make(chan request),
		done: make(chan struct{}),
	}
	go r.run()
	return r
}

func (r *Registry) run() {
	defer close(r.done)
	devices := map[string]string{}
	for req := range r.reqs {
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
	close(r.reqs)
	<-r.done
}
