package manifest

import (
	"fmt"
	"hash/fnv"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// checksum is a stand-in checksum: it doesn't sort like the file names.
func checksum(f string) string {
	h := fnv.New32a()
	h.Write([]byte(f))
	return fmt.Sprintf("%08x", h.Sum32())
}

// summer computes checksums, taking the given fake time per file, and
// records how many ran at once.
type summer struct {
	took     func(f string) time.Duration
	mu       sync.Mutex
	inFlight int
	most     int
}

func (s *summer) sum(f string) string {
	s.mu.Lock()
	s.inFlight++
	s.most = max(s.most, s.inFlight)
	s.mu.Unlock()

	time.Sleep(s.took(f))

	s.mu.Lock()
	s.inFlight--
	s.mu.Unlock()
	return checksum(f)
}

func want(files []string) []string {
	var out []string
	for _, f := range files {
		out = append(out, checksum(f))
	}
	return out
}

func filesN(n int) []string {
	var files []string
	for i := range n {
		files = append(files, fmt.Sprintf("assets/img%02d.png", i))
	}
	return files
}

// Earlier files take longer, so they finish last.
func TestChecksumsInInputOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		files := filesN(9)
		s := &summer{took: func(f string) time.Duration {
			return time.Duration(100-int(f[len(f)-5])) * time.Second
		}}
		if got := Checksums(files, 3, s.sum); !slices.Equal(got, want(files)) {
			t.Errorf("Checksums = %q,\nwant %q", got, want(files))
		}
	})
}

func TestChecksumsMixedSizesAndRepeats(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		files := []string{"b.bin", "a.bin", "big.iso", "b.bin", "c.txt", "a.bin", "zz.log", "big.iso"}
		s := &summer{took: func(f string) time.Duration { return time.Duration(len(f)%4+1) * time.Second }}
		if got := Checksums(files, 2, s.sum); !slices.Equal(got, want(files)) {
			t.Errorf("Checksums = %q,\nwant %q", got, want(files))
		}
	})
}

func TestChecksumsUsesExactlyWorkers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		files := filesN(10)
		s := &summer{took: func(string) time.Duration { return time.Second }}
		start := time.Now()
		got := Checksums(files, 3, s.sum)
		if !slices.Equal(got, want(files)) {
			t.Errorf("Checksums = %q,\nwant %q", got, want(files))
		}
		if s.most != 3 {
			t.Errorf("at most %d checksums ran at once, want exactly 3", s.most)
		}
		// 10 one-second checksums, 3 at a time, take 4 seconds.
		if d := time.Since(start); d != 4*time.Second {
			t.Errorf("10 one-second checksums with 3 workers took %v, want 4s", d)
		}
	})
}

func TestChecksumsMoreWorkersThanFiles(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		files := filesN(2)
		s := &summer{took: func(string) time.Duration { return time.Second }}
		start := time.Now()
		got := Checksums(files, 6, s.sum)
		if !slices.Equal(got, want(files)) || time.Since(start) != time.Second {
			t.Errorf("2 files, 6 workers: %q after %v, want %q after 1s", got, time.Since(start), want(files))
		}
	})
}

func TestChecksumsNoFiles(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &summer{took: func(string) time.Duration { return time.Second }}
		if got := Checksums(nil, 3, s.sum); len(got) != 0 {
			t.Errorf("Checksums(nil) = %q, want none", got)
		}
	})
}
