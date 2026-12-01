package queue

import (
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// goid returns the id of the calling goroutine, from its stack header.
func goid() string {
	buf := make([]byte, 64)
	buf = buf[:runtime.Stack(buf, false)]
	return strings.Fields(string(buf))[1]
}

func TestRunDeliversEveryItemInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 100
		caller := goid()
		var got []int
		Run(n, 3, func(i int) int {
			if goid() == caller {
				t.Errorf("produce(%d) ran in Run itself: run the producer on a goroutine Run starts", i)
			}
			return i * i
		}, func(v int) {
			if goid() != caller {
				t.Errorf("consume(%d) ran on another goroutine: Run should call consume itself, without starting a goroutine for it", v)
			}
			got = append(got, v)
		})
		if len(got) != n {
			t.Fatalf("consume was called %d times, want %d", len(got), n)
		}
		for i, v := range got {
			if v != i*i {
				t.Fatalf("consume call %d got %d, want produce(%d) = %d: items should arrive in order", i, v, i, i*i)
			}
		}
	})
}

func TestRunBufferBoundsTheProducer(t *testing.T) {
	for _, capacity := range []int{0, 1, 3} {
		synctest.Test(t, func(t *testing.T) {
			const n = 10
			var produced atomic.Int32
			release := make(chan struct{})
			done := make(chan struct{})
			go func() {
				defer close(done)
				first := true
				Run(n, capacity, func(i int) int {
					produced.Add(1)
					return i
				}, func(int) {
					if first {
						first = false
						<-release
					}
				})
			}()
			synctest.Wait()
			if got, want := produced.Load(), int32(capacity+2); got != want {
				t.Errorf("with capacity %d, while the consumer was stuck on the first item the producer produced %d items, want %d (the one being consumed, %d waiting in the buffer, one waiting to be sent)",
					capacity, got, want, capacity)
			}
			close(release)
			select {
			case <-done:
			case <-time.After(time.Minute):
				t.Fatal("Run still hadn't returned a minute after the consumer was released")
			}
			if got := produced.Load(); got != n {
				t.Errorf("produce was called %d times, want %d", got, n)
			}
		})
	}
}

func TestRunProducerAndConsumerOverlap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 5
		start := time.Now()
		Run(n, 2, func(i int) int {
			time.Sleep(time.Second)
			return i
		}, func(int) {
			time.Sleep(time.Second)
		})
		if d := time.Since(start); d != (n+1)*time.Second {
			t.Errorf("%d items taking 1s to produce and 1s to consume took %v, want %v: the producer should work on the next item while the consumer handles this one", n, d, (n+1)*time.Second)
		}
	})
}

func TestRunNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		Run(0, 2, func(i int) int { t.Errorf("produce(%d) called with n = 0", i); return 0 },
			func(int) { t.Error("consume called with n = 0") })
	})
}
