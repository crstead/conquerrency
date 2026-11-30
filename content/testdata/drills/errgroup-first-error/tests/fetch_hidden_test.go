package fetch

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// slowOK takes a minute to fetch url, unless ctx is cancelled first.
func slowOK(ctx context.Context, url string) (string, error) {
	select {
	case <-time.After(time.Minute):
		return "body of " + url, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func TestFetchAllReturnsBodiesInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		delay := map[string]time.Duration{"a": 3 * time.Second, "b": time.Second, "c": 2 * time.Second}
		start := time.Now()
		got, err := FetchAll(t.Context(), []string{"a", "b", "c"}, func(ctx context.Context, url string) (string, error) {
			time.Sleep(delay[url])
			return "body of " + url, nil
		})
		if err != nil {
			t.Fatalf("FetchAll returned error %v, want nil", err)
		}
		if want := []string{"body of a", "body of b", "body of c"}; !slices.Equal(got, want) {
			t.Errorf("FetchAll = %q, want %q (in input order)", got, want)
		}
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("fetches of 3s, 1s and 2s took %v, want 3s: run them all at once", d)
		}
	})
}

func TestFirstErrorCancelsTheRest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errBad := errors.New("bad gateway")
		var cancelled atomic.Int32
		start := time.Now()
		got, err := FetchAll(t.Context(), []string{"a", "bad", "c", "d"}, func(ctx context.Context, url string) (string, error) {
			if url == "bad" {
				time.Sleep(time.Second)
				return "", errBad
			}
			body, err := slowOK(ctx, url)
			if err != nil {
				cancelled.Add(1)
			}
			return body, err
		})
		if !errors.Is(err, errBad) {
			t.Errorf("FetchAll returned error %v, want the failing fetch's error %v", err, errBad)
		}
		if got != nil {
			t.Errorf("FetchAll returned %q with the error, want nil", got)
		}
		if n := cancelled.Load(); n != 3 {
			t.Errorf("%d of the other 3 fetches saw their context cancelled, want all 3: pass errgroup's context to fetch", n)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("a fetch failed at 1s but FetchAll returned after %v, want 1s", d)
		}
	})
}

func TestFirstErrorWinsAndAllFetchesFinish(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errFirst, errSecond := errors.New("first"), errors.New("second")
		var finished atomic.Int32
		start := time.Now()
		_, err := FetchAll(t.Context(), []string{"x", "y"}, func(ctx context.Context, url string) (string, error) {
			// These ignore ctx, so cancelling can't stop them early.
			defer finished.Add(1)
			if url == "x" {
				time.Sleep(time.Second)
				return "", errFirst
			}
			time.Sleep(2 * time.Second)
			return "", errSecond
		})
		if !errors.Is(err, errFirst) {
			t.Errorf("fetches failed at 1s and 2s; FetchAll returned %v, want the first error, %v", err, errFirst)
		}
		if n := finished.Load(); n != 2 {
			t.Errorf("FetchAll returned with %d of 2 fetches finished: wait for all of them, even after an error", n)
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("FetchAll returned after %v, want 2s, when the last fetch returned", d)
		}
	})
}

func TestCancellingTheCallerStopsEverything(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(time.Second, cancel)
		start := time.Now()
		_, err := FetchAll(ctx, []string{"a", "b"}, slowOK)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("FetchAll returned %v after the caller's context was cancelled, want context.Canceled", err)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("the caller's context was cancelled at 1s but FetchAll returned after %v, want 1s", d)
		}
	})
}

func TestFetchAllOfNothing(t *testing.T) {
	got, err := FetchAll(t.Context(), nil, func(ctx context.Context, url string) (string, error) {
		t.Errorf("fetch(%q) called with no URLs", url)
		return "", nil
	})
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("FetchAll with no URLs = %#v, %v; want an empty slice and nil", got, err)
	}
}

func TestUsesErrgroupWithContext(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	imported, withContext := false, false
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "golang.org/x/sync/errgroup" {
				imported = true
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "WithContext" {
				withContext = true
			}
			return true
		})
	}
	if !imported || !withContext {
		t.Error("use golang.org/x/sync/errgroup, with errgroup.WithContext")
	}
}
