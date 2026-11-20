package ship

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// compressor "compresses" chunk i to its first byte, taking took(i) of fake
// time and ignoring ctx, and counts the compressions started.
type compressor struct {
	took    func(i int) time.Duration
	mu      sync.Mutex
	started int
}

func (c *compressor) compress(_ context.Context, chunk []byte) []byte {
	c.mu.Lock()
	c.started++
	c.mu.Unlock()
	time.Sleep(c.took(int(chunk[0])))
	return chunk[:1]
}

func (c *compressor) startedSoFar() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.started
}

// chunksN makes n chunks; chunk i starts with byte i.
func chunksN(n int) [][]byte {
	var chunks [][]byte
	for i := range n {
		chunks = append(chunks, []byte{byte(i), 'l', 'o', 'g'})
	}
	return chunks
}

// settle lets everything the test started finish; synctest then fails if
// anything is still blocked.
func settle() {
	time.Sleep(24 * time.Hour)
	synctest.Wait()
}

// sentAt works out when each chunk should arrive with a caller that
// receives at once: a chunk goes out when it and every earlier chunk are
// compressed, and chunk i can only start once chunk i-ahead has gone out.
func sentAt(took []int, ahead int) []time.Duration {
	sent := make([]int, len(took))
	for i, d := range took {
		start := 0
		if i >= ahead {
			start = sent[i-ahead]
		}
		sent[i] = start + d
		if i > 0 {
			sent[i] = max(sent[i], sent[i-1])
		}
	}
	var out []time.Duration
	for _, s := range sent {
		out = append(out, time.Duration(s)*time.Second)
	}
	return out
}

func TestCompressStreamsInOrder(t *testing.T) {
	for _, tc := range []struct {
		took  []int
		ahead int
	}{
		{[]int{3, 1, 1, 4, 1, 2, 1, 1}, 3},
		{[]int{1, 5, 1, 1, 1, 1, 3, 1}, 2},
		{[]int{2, 1, 2, 1}, 1},
	} {
		synctest.Test(t, func(t *testing.T) {
			c := &compressor{took: func(i int) time.Duration { return time.Duration(tc.took[i]) * time.Second }}
			want := sentAt(tc.took, tc.ahead)
			start := time.Now()
			i := 0
			for got := range Compress(context.Background(), chunksN(len(tc.took)), tc.ahead, c.compress) {
				if len(got) != 1 || int(got[0]) != i {
					t.Fatalf("chunk %d: got %v, want chunk %d", i, got, i)
				}
				if at := time.Since(start); at != want[i] {
					t.Errorf("ahead %d, times %v: chunk %d arrived after %v, want %v", tc.ahead, tc.took, i, at, want[i])
				}
				i++
			}
			if i != len(tc.took) {
				t.Errorf("got %d chunks, want %d", i, len(tc.took))
			}
			settle()
		})
	}
}

// A slow caller: compressing is quick, but the caller takes a minute per
// chunk, so chunks pile up in hand unless Compress holds back.
func TestCompressHoldsAtMostAhead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n, ahead = 10, 3
		c := &compressor{took: func(int) time.Duration { return time.Second }}
		ch := Compress(context.Background(), chunksN(n), ahead, c.compress)
		received := 0
		for {
			time.Sleep(time.Minute)
			synctest.Wait()
			if inHand, want := c.startedSoFar()-received, min(ahead, n-received); inHand != want {
				t.Fatalf("after receiving %d chunks: %d in hand, want %d", received, inHand, want)
			}
			if _, ok := <-ch; !ok {
				break
			}
			received++
		}
		if received != n {
			t.Errorf("received %d chunks, want %d", received, n)
		}
		settle()
	})
}

// The first chunk is very slow (and its compression ignores ctx); when the
// upload is cancelled, the caller's range must end straight away.
func TestCompressCancelWhileWaitingForAChunk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &compressor{took: func(i int) time.Duration {
			if i == 0 {
				return time.Hour
			}
			return time.Second
		}}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		start := time.Now()
		for got := range Compress(ctx, chunksN(6), 3, c.compress) {
			t.Errorf("received chunk %v before chunk 0 was ready", got)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("cancelled after 1s, but the channel was closed after %v", d)
		}
		settle()
	})
}

// The caller stops receiving, with a chunk ready to send, and then cancels.
func TestCompressCancelAfterCallerStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &compressor{took: func(int) time.Duration { return time.Second }}
		ctx, cancel := context.WithCancel(context.Background())
		ch := Compress(ctx, chunksN(8), 2, c.compress)
		time.Sleep(time.Minute) // the first chunks are ready, and nobody receives
		cancel()
		synctest.Wait()
		if got, ok := <-ch; ok {
			t.Errorf("received %v after cancelling; the channel should be closed", got)
		}
		settle()
	})
}

func TestCompressAlreadyCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &compressor{took: func(int) time.Duration { return time.Second }}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		start := time.Now()
		for range Compress(ctx, chunksN(5), 2, c.compress) {
		}
		if d := time.Since(start); d != 0 {
			t.Errorf("with ctx already done, the channel closed after %v, want at once", d)
		}
		settle()
	})
}

func TestCompressNoChunks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &compressor{took: func(int) time.Duration { return time.Second }}
		if got, ok := <-Compress(context.Background(), nil, 2, c.compress); ok {
			t.Fatalf("received %v with no chunks; the channel should be closed", got)
		}
		settle()
	})
}
