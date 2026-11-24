package telemetry

import (
	"sync"
	"time"
)

// Reading is one temperature reading from a freezer's sensor.
type Reading struct {
	Sensor  string
	Celsius float64
}

// Run stores the readings from every sensor until all of them have closed
// their channels, at the end of the shift. It writes them to the
// time-series database with write, in batches of up to size: a batch is
// written when it's full, or maxWait after its first reading if it isn't
// full by then.
func Run(sensors []<-chan Reading, size int, maxWait time.Duration, write func([]Reading)) {
	// Merge the sensors into one channel, closed once they're all done.
	in := make(chan Reading)
	var wg sync.WaitGroup
	for _, s := range sensors {
		wg.Go(func() {
			for r := range s {
				in <- r
			}
		})
	}
	go func() {
		wg.Wait()
		close(in)
	}()

	t := time.NewTimer(maxWait)
	t.Stop()
	defer t.Stop()
	var batch []Reading
	for {
		select {
		case r, ok := <-in:
			if !ok {
				// The end of the shift: the readings since the last write
				// are the tail, and nothing else will ever write them.
				if len(batch) > 0 {
					write(batch)
				}
				return
			}
			batch = append(batch, r)
			if len(batch) == 1 {
				t.Reset(maxWait)
			}
			if len(batch) == size {
				t.Stop()
				write(batch)
				batch = nil
			}
		case <-t.C:
			write(batch)
			batch = nil
		}
	}
}
