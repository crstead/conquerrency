package reindex

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// store has pages of perPage document IDs, doc-0, doc-1, ...; listing a
// page takes listDelay.
func store(pages, perPage int, listDelay time.Duration) ListFunc {
	return func(ctx context.Context, page int) ([]string, error) {
		select {
		case <-time.After(listDelay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		if page >= pages {
			return nil, nil
		}
		var ids []string
		for i := range perPage {
			ids = append(ids, fmt.Sprintf("doc-%d", page*perPage+i))
		}
		return ids, nil
	}
}

type indexer struct {
	mu          sync.Mutex
	active, max int
	indexed     map[string]int
	fail        map[string]time.Duration // these IDs fail after their delay
	err         error
}

// index takes 10ms per document, or fails for the IDs in fail.
func (ix *indexer) index(ctx context.Context, id string) error {
	ix.mu.Lock()
	ix.active++
	ix.max = max(ix.max, ix.active)
	ix.mu.Unlock()
	defer func() {
		ix.mu.Lock()
		ix.active--
		ix.mu.Unlock()
	}()
	if d, ok := ix.fail[id]; ok {
		time.Sleep(d)
		return ix.err
	}
	select {
	case <-time.After(10 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}
	ix.mu.Lock()
	ix.indexed[id]++
	ix.mu.Unlock()
	return nil
}

func newIndexer() *indexer { return &indexer{indexed: map[string]int{}} }

func TestEveryDocumentOnceWorkersBusy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ix := newIndexer()
		start := time.Now()
		if err := Reindex(context.Background(), store(4, 10, 0), ix.index, 4); err != nil {
			t.Fatalf("Reindex = %v, want nil", err)
		}
		if len(ix.indexed) != 40 {
			t.Errorf("%d documents indexed, want 40", len(ix.indexed))
		}
		for id, n := range ix.indexed {
			if n != 1 {
				t.Errorf("%s indexed %d times, want once", id, n)
			}
		}
		if ix.max != 4 {
			t.Errorf("at most %d documents were indexed at once, want 4", ix.max)
		}
		if took := time.Since(start); took != 100*time.Millisecond {
			t.Errorf("40 documents, 10ms each, 4 at a time, took %v, want 100ms", took)
		}
	})
}

func TestIndexFailureAbortsTheRebuild(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errMapping := errors.New("mapping conflict")
		ix := newIndexer()
		ix.fail = map[string]time.Duration{"doc-0": 5 * time.Millisecond}
		ix.err = errMapping
		start := time.Now()
		err := Reindex(context.Background(), store(10, 100, 0), ix.index, 3)
		if !errors.Is(err, errMapping) || err.Error() != "indexing doc-0: mapping conflict" {
			t.Errorf("Reindex = %v, want indexing doc-0: mapping conflict", err)
		}
		if took := time.Since(start); took != 5*time.Millisecond {
			t.Errorf("Reindex returned after %v, want 5ms, when doc-0 failed", took)
		}
	})
}

func TestFailureLateInTheRebuild(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errDown := errors.New("index unavailable")
		ix := newIndexer()
		ix.fail = map[string]time.Duration{"doc-57": 3 * time.Millisecond}
		ix.err = errDown
		err := Reindex(context.Background(), store(5, 20, time.Millisecond), ix.index, 2)
		if !errors.Is(err, errDown) {
			t.Errorf("Reindex = %v, want %v", err, errDown)
		}
		if ix.active != 0 {
			t.Errorf("Reindex returned while %d documents were still being indexed", ix.active)
		}
	})
}

func TestListFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errStore := errors.New("store unavailable")
		good := store(10, 5, 0)
		list := func(ctx context.Context, page int) ([]string, error) {
			if page == 2 {
				return nil, errStore
			}
			return good(ctx, page)
		}
		err := Reindex(context.Background(), list, newIndexer().index, 3)
		if !errors.Is(err, errStore) {
			t.Errorf("Reindex = %v, want %v", err, errStore)
		}
	})
}

func TestCallerCancels(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Millisecond)
		defer cancel()
		start := time.Now()
		err := Reindex(ctx, store(50, 100, 0), newIndexer().index, 4)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Reindex = %v, want DeadlineExceeded", err)
		}
		if took := time.Since(start); took != 35*time.Millisecond {
			t.Errorf("Reindex returned after %v, want 35ms", took)
		}
	})
}

func TestEmptyStore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if err := Reindex(context.Background(), store(0, 10, 0), newIndexer().index, 3); err != nil {
			t.Errorf("Reindex(empty store) = %v, want nil", err)
		}
	})
}
