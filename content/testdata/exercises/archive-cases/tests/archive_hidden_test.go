package archive

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var errDiskFull = errors.New("cold storage: disk full")

// store is a fake cold store. Copying a folder takes took[folder] (default
// one hour) unless its context is done first; folders in failAfter fail
// after that long instead.
type store struct {
	took      map[string]time.Duration
	failAfter map[string]time.Duration

	mu      sync.Mutex
	started []string
	copied  []string
	inside  int
	most    int
}

func (s *store) copy(ctx context.Context, folder string) error {
	s.mu.Lock()
	s.started = append(s.started, folder)
	s.inside++
	s.most = max(s.most, s.inside)
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.inside--
		s.mu.Unlock()
	}()

	if d, ok := s.failAfter[folder]; ok {
		select {
		case <-time.After(d):
			return errDiskFull
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	d, ok := s.took[folder]
	if !ok {
		d = time.Hour
	}
	select {
	case <-time.After(d):
	case <-ctx.Done():
		return ctx.Err()
	}
	s.mu.Lock()
	s.copied = append(s.copied, folder)
	s.mu.Unlock()
	return nil
}

func folders(n int) []string {
	var ts []string
	for i := range n {
		ts = append(ts, fmt.Sprintf("t%02d", i))
	}
	return ts
}

func TestArchiveRunsWorkersAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &store{took: map[string]time.Duration{}}
		ts := folders(9)
		for _, tb := range ts {
			s.took[tb] = time.Second
		}
		start := time.Now()
		if err := Archive(context.Background(), ts, 3, s.copy); err != nil {
			t.Fatalf("Archive = %v, want nil", err)
		}
		slices.Sort(s.copied)
		if !slices.Equal(s.copied, ts) {
			t.Errorf("copied %q, want every folder once", s.copied)
		}
		if s.most != 3 {
			t.Errorf("at most %d copies ran at once, want 3", s.most)
		}
		if elapsed := time.Since(start); elapsed != 3*time.Second {
			t.Errorf("Archive took %v, want 3s", elapsed)
		}
	})
}

func TestFirstFailureCancelsTheRest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &store{failAfter: map[string]time.Duration{"t01": time.Second}}
		start := time.Now()
		err := Archive(context.Background(), folders(10), 2, s.copy)
		if !errors.Is(err, errDiskFull) {
			t.Fatalf("Archive = %v, want the disk-full failure", err)
		}
		if elapsed := time.Since(start); elapsed != time.Second {
			t.Errorf("Archive returned after %v, want 1s: the copy in flight should be cancelled", elapsed)
		}
		if len(s.started) != 2 {
			t.Errorf("copies started: %q, want only the first two", s.started)
		}
		time.Sleep(2 * time.Hour)
		synctest.Wait()
	})
}

func TestFailureWithManyFoldersLeft(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for range 5 {
			s := &store{failAfter: map[string]time.Duration{"t00": time.Minute}}
			if err := Archive(context.Background(), folders(20), 4, s.copy); !errors.Is(err, errDiskFull) {
				t.Fatalf("Archive = %v, want the disk-full failure", err)
			}
		}
		time.Sleep(2 * time.Hour)
		synctest.Wait()
	})
}

func TestCallerCancelReturnsCause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errShutdown := errors.New("archiver shutting down")
		ctx, cancel := context.WithCancelCause(context.Background())
		time.AfterFunc(10*time.Minute, func() { cancel(errShutdown) })
		s := &store{}
		start := time.Now()
		err := Archive(ctx, folders(6), 3, s.copy)
		if !errors.Is(err, errShutdown) {
			t.Fatalf("Archive = %v, want the cause %v", err, errShutdown)
		}
		if elapsed := time.Since(start); elapsed != 10*time.Minute {
			t.Errorf("Archive returned after %v, want 10m", elapsed)
		}
		if len(s.started) != 3 {
			t.Errorf("copies started: %q, want 3", s.started)
		}
		time.Sleep(2 * time.Hour)
		synctest.Wait()
	})
}

func TestCallerDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		err := Archive(ctx, folders(8), 2, (&store{}).copy)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Archive = %v, want context.DeadlineExceeded", err)
		}
		time.Sleep(2 * time.Hour)
		synctest.Wait()
	})
}

func TestNoFolders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if err := Archive(context.Background(), nil, 3, (&store{}).copy); err != nil {
			t.Fatalf("Archive = %v, want nil", err)
		}
	})
}
