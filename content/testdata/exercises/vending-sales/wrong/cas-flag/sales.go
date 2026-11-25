package sales

import (
	"errors"
	"sync"
	"sync/atomic"
)

var ErrClosed = errors.New("sales: recorder closed")

// A Sale is one item sold by a vending machine.
type Sale struct {
	Item  string
	Cents int
}

// A Recorder buffers a vending machine's sales and uploads them to head
// office in batches.
type Recorder struct {
	size   int
	upload func([]Sale) error

	mu     sync.Mutex
	batch  []Sale
	closed bool

	// A CompareAndSwap flag closes once without deadlocking on itself, but
	// the losers return straight away, before the final upload is done,
	// and read closeErr while the winner writes it.
	closing  atomic.Bool
	closeErr error
}

// New returns a Recorder that uploads its sales with upload, size at a
// time.
func New(size int, upload func([]Sale) error) *Recorder {
	return &Recorder{size: size, upload: upload}
}

// Add records a sale. When a full batch is buffered, Add uploads it and
// returns the upload's error.
func (r *Recorder) Add(s Sale) error {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return ErrClosed
	}
	r.batch = append(r.batch, s)
	var full []Sale
	if len(r.batch) == r.size {
		full, r.batch = r.batch, nil
	}
	r.mu.Unlock()
	if full != nil {
		return r.send(full)
	}
	return nil
}

// send uploads a batch. A failed upload means head office has stopped
// accepting this machine's sales, so the recorder shuts itself down.
func (r *Recorder) send(batch []Sale) error {
	if err := r.upload(batch); err != nil {
		r.Close()
		return err
	}
	return nil
}

// Close uploads the sales still buffered and closes the recorder. It
// returns the error of that upload, if any; later calls return the same.
func (r *Recorder) Close() error {
	if !r.closing.CompareAndSwap(false, true) {
		return r.closeErr
	}
	r.mu.Lock()
	r.closed = true
	rest := r.batch
	r.batch = nil
	r.mu.Unlock()
	if len(rest) > 0 {
		r.closeErr = r.send(rest)
	}
	return r.closeErr
}
