package each

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestForEachRunsAtMostLimitAtOnce(t *testing.T) {
	for _, c := range []struct {
		items, limit int
		want         time.Duration
	}{
		{10, 3, 4 * time.Second},
		{4, 1, 4 * time.Second},
		{2, 5, time.Second},
	} {
		t.Run(fmt.Sprintf("%d items with limit %d", c.items, c.limit), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				items := make([]int, c.items)
				for i := range items {
					items[i] = i
				}
				var mu sync.Mutex
				calls := map[int]int{}
				running, most := 0, 0
				start := time.Now()
				err := ForEach(t.Context(), items, c.limit, func(ctx context.Context, item int) error {
					mu.Lock()
					calls[item]++
					running++
					most = max(most, running)
					mu.Unlock()
					time.Sleep(time.Second)
					mu.Lock()
					running--
					mu.Unlock()
					return nil
				})
				if err != nil {
					t.Errorf("ForEach returned %v, want nil", err)
				}
				mu.Lock()
				defer mu.Unlock()
				for _, item := range items {
					if calls[item] != 1 {
						t.Errorf("f was called %d times for item %d, want once for every item", calls[item], item)
						break
					}
				}
				if want := min(c.items, c.limit); most != want {
					t.Errorf("%d items with limit %d: %d calls ran at once, want %d", c.items, c.limit, most, want)
				}
				if d := time.Since(start); d != c.want {
					t.Errorf("%d one-second calls with limit %d took %v, want %v", c.items, c.limit, d, c.want)
				}
			})
		})
	}
}

func TestFirstErrorCancelsTheOtherCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errBad := errors.New("bad item")
		items := make([]int, 10)
		for i := range items {
			items[i] = i
		}
		var others, cancelled atomic.Int32
		start := time.Now()
		err := ForEach(t.Context(), items, 2, func(ctx context.Context, item int) error {
			if item == 0 {
				time.Sleep(time.Second)
				return errBad
			}
			others.Add(1)
			select {
			case <-time.After(time.Minute):
				return nil
			case <-ctx.Done():
				cancelled.Add(1)
				return ctx.Err()
			}
		})
		if !errors.Is(err, errBad) {
			t.Errorf("ForEach returned %v, want the first error, %v", err, errBad)
		}
		if o, c := others.Load(), cancelled.Load(); c != o {
			t.Errorf("only %d of the %d other calls saw their context cancelled after the first error: pass errgroup's context to f", c, o)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("a call failed at 1s and the rest give up once cancelled, but ForEach returned after %v, want 1s", d)
		}
	})
}

func TestCancellingTheCallerStopsEverything(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(time.Second, cancel)
		start := time.Now()
		err := ForEach(ctx, []string{"a", "b", "c"}, 2, func(ctx context.Context, item string) error {
			select {
			case <-time.After(time.Minute):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("ForEach returned %v after the caller's context was cancelled, want context.Canceled", err)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("the caller's context was cancelled at 1s but ForEach returned after %v, want 1s", d)
		}
	})
}

func TestForEachOfNothing(t *testing.T) {
	err := ForEach(t.Context(), []int{}, 2, func(ctx context.Context, item int) error {
		t.Errorf("f(%d) called with no items", item)
		return nil
	})
	if err != nil {
		t.Errorf("ForEach with no items = %v, want nil", err)
	}
}

func TestUsesSetLimit(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	imported, setLimit, withContext := false, false, false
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
			switch n := n.(type) {
			case *ast.SelectorExpr:
				setLimit = setLimit || n.Sel.Name == "SetLimit"
				withContext = withContext || n.Sel.Name == "WithContext"
			case *ast.GoStmt:
				t.Errorf("%s has a go statement: let the group start the goroutines with g.Go", e.Name())
			case *ast.ChanType:
				t.Errorf("%s uses a channel: the group's SetLimit is the only bound needed", e.Name())
			}
			return true
		})
	}
	if !imported || !withContext || !setLimit {
		t.Error("use golang.org/x/sync/errgroup: errgroup.WithContext, then SetLimit on the group")
	}
}
