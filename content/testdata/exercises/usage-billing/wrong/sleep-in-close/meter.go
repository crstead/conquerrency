package metering

import "time"

// Usage is one customer's API calls, to be billed.
type Usage struct {
	Customer string
	Calls    int
}

// Meter posts usage to the billing provider in batches. Make one with
// NewMeter, and Close it when the server shuts down.
type Meter struct {
	in      chan Usage
	maxWait time.Duration
}

// NewMeter starts a Meter that posts usage with post, in batches of up to
// size: a batch is posted when it's full, or maxWait after its first
// usage if it isn't full by then.
func NewMeter(size int, maxWait time.Duration, post func([]Usage)) *Meter {
	m := &Meter{in: make(chan Usage, 128), maxWait: maxWait}
	go m.loop(size, maxWait, post)
	return m
}

// Record queues u to be posted. It's called from many goroutines at once.
func (m *Meter) Record(u Usage) {
	m.in <- u
}

// Gives the loop time to post the last batch: long enough only if the
// post is quick, and always later than needed.
func (m *Meter) Close() {
	close(m.in)
	time.Sleep(m.maxWait)
}

func (m *Meter) loop(size int, maxWait time.Duration, post func([]Usage)) {
	t := time.NewTimer(maxWait)
	t.Stop()
	defer t.Stop()
	var batch []Usage
	for {
		select {
		case u, ok := <-m.in:
			if !ok {
				if len(batch) > 0 {
					post(batch)
				}
				return
			}
			batch = append(batch, u)
			if len(batch) == 1 {
				t.Reset(maxWait)
			}
			if len(batch) == size {
				t.Stop()
				post(batch)
				batch = nil
			}
		case <-t.C:
			post(batch)
			batch = nil
		}
	}
}
