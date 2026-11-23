package asynclog

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// buffer is an io.Writer that is safe for concurrent use. If delay is set,
// each write takes that long.
type buffer struct {
	delay time.Duration
	mu    sync.Mutex
	b     bytes.Buffer
}

func (b *buffer) Write(p []byte) (int, error) {
	time.Sleep(b.delay)
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *buffer) lines() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.Split(strings.TrimSuffix(b.b.String(), "\n"), "\n")
}

// Each write takes one second of fake time. Log must return at once while
// there is room in the queue, and Close must wait for every queued line.
func TestSlowWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := &buffer{delay: time.Second}
		l := New(w)
		start := time.Now()
		var want []string
		for i := range 30 {
			line := fmt.Sprintf("line %d", i)
			if err := l.Log(line); err != nil {
				t.Fatalf("Log(%q) = %v, want nil", line, err)
			}
			want = append(want, line)
		}
		if d := time.Since(start); d != 0 {
			t.Fatalf("30 calls to Log took %v; Log shouldn't wait for writes while the queue has room", d)
		}
		l.Close()
		if d := time.Since(start); d != 30*time.Second {
			t.Errorf("Close returned after %v, want 30s (once every queued line is written)", d)
		}
		if got := w.lines(); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("wrote %q, want %q", got, want)
		}
	})
}

func TestCloseWithNothingLogged(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var w buffer
		l := New(&w)
		l.Close()
		for range 3 {
			if err := l.Log("late"); !errors.Is(err, ErrClosed) {
				t.Fatalf("Log after Close = %v, want ErrClosed", err)
			}
		}
		if s := w.b.String(); s != "" {
			t.Errorf("wrote %q, want nothing", s)
		}
	})
}

// Many goroutines keep logging while Close runs. Each Log either succeeds,
// and its line is written before Close returns, or returns ErrClosed. Nothing
// may panic, race or be lost.
func TestLogWhileClosing(t *testing.T) {
	const loggers, perLogger = 8, 200
	for round := range 5 {
		w := &buffer{}
		l := New(w)
		accepted := make([][]string, loggers)
		started := make(chan struct{}, loggers)
		var wg sync.WaitGroup
		for g := range loggers {
			wg.Go(func() {
				closed := false
				for i := range perLogger {
					if i == 10 {
						started <- struct{}{}
					}
					line := fmt.Sprintf("%d-%d", g, i)
					switch err := l.Log(line); {
					case err == nil && closed:
						t.Errorf("Log(%q) succeeded after an earlier Log returned ErrClosed", line)
					case err == nil:
						accepted[g] = append(accepted[g], line)
					case errors.Is(err, ErrClosed):
						closed = true
					default:
						t.Errorf("Log(%q) = %v, want nil or ErrClosed", line, err)
					}
				}
			})
		}
		for range loggers {
			<-started
		}
		l.Close()
		wg.Wait()

		got := make([][]string, loggers)
		for _, line := range w.lines() {
			var g, i int
			if _, err := fmt.Sscanf(line, "%d-%d", &g, &i); err != nil || g < 0 || g >= loggers {
				t.Fatalf("round %d: wrote line %q, which no logger logged", round, line)
			}
			got[g] = append(got[g], line)
		}
		for g := range loggers {
			if a, b := strings.Join(got[g], ","), strings.Join(accepted[g], ","); a != b {
				t.Fatalf("round %d: logger %d: wrote %d lines, but Log accepted %d (lines must be written in order, and every accepted line before Close returns)",
					round, g, len(got[g]), len(accepted[g]))
			}
		}
	}
}
