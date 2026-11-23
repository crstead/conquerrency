package bucket

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// bucketOf builds a folder tree from file paths; a path ending in "/" is an
// empty folder. Each folder lists its subfolders first, then its files.
func bucketOf(paths ...string) map[string][]Entry {
	tree := map[string][]Entry{}
	add := func(dir string, e Entry) {
		if !slices.Contains(tree[dir], e) {
			tree[dir] = append(tree[dir], e)
		}
	}
	for _, p := range paths {
		isDir := strings.HasSuffix(p, "/")
		p = strings.TrimSuffix(p, "/")
		if isDir {
			if _, ok := tree[p]; !ok {
				tree[p] = nil
			}
		}
		for p != "." && strings.Contains(p, "/") {
			dir := path.Dir(p)
			add(dir, Entry{p, isDir})
			p, isDir = dir, true
		}
	}
	for dir, es := range tree {
		slices.SortStableFunc(es, func(a, b Entry) int {
			switch {
			case a.IsDir == b.IsDir:
				return 0
			case a.IsDir:
				return -1
			default:
				return 1
			}
		})
		tree[dir] = es
	}
	return tree
}

// lister lists folders of tree, each listing taking a second of fake time,
// and records how many listings ran at once.
type lister struct {
	tree map[string][]Entry

	mu       sync.Mutex
	inFlight int
	most     int
	listed   []string
}

func (l *lister) list(dir string) []Entry {
	l.mu.Lock()
	l.inFlight++
	l.most = max(l.most, l.inFlight)
	l.listed = append(l.listed, dir)
	l.mu.Unlock()

	time.Sleep(time.Second)

	l.mu.Lock()
	l.inFlight--
	l.mu.Unlock()
	return l.tree[dir]
}

func depth(p string) time.Duration {
	return time.Duration(strings.Count(p, "/")) * time.Second
}

// With no effective limit, a file at depth d is found after d listings, one
// after the other, so it must arrive after d seconds.
func TestWalkStreamsFilesAsListed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		files := []string{
			"r/a", "r/b",
			"r/x/c", "r/x/y/d", "r/x/y/z/e",
			"r/p/f", "r/p/q/g",
		}
		l := &lister{tree: bucketOf(files...)}
		start := time.Now()
		ch := Walk("r", l.list, 100)
		if d := time.Since(start); d != 0 {
			t.Fatalf("Walk took %v to return; it should return at once", d)
		}
		var got []string
		for f := range ch {
			if at, want := time.Since(start), depth(f); at != want {
				t.Errorf("%s received after %v, want %v (as soon as its folder was listed)", f, at, want)
			}
			got = append(got, f)
		}
		slices.Sort(got)
		slices.Sort(files)
		if !slices.Equal(got, files) {
			t.Errorf("got files %q, want %q", got, files)
		}
		if d := time.Since(start); d != 4*time.Second {
			t.Errorf("channel closed after %v, want 4s (when the deepest folder was listed)", d)
		}
	})
}

// Folders that hold only folders: every walker's last act is to start the
// walkers of its subfolders.
func TestWalkFoldersOfFolders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var paths []string
		for i := range 4 {
			for j := range 4 {
				paths = append(paths, fmt.Sprintf("r/%d/%d/", i, j))
			}
		}
		paths = append(paths, "r/3/3/deep/end")
		l := &lister{tree: bucketOf(paths...)}
		start := time.Now()
		var got []string
		for f := range Walk("r", l.list, 100) {
			got = append(got, f)
		}
		if want := []string{"r/3/3/deep/end"}; !slices.Equal(got, want) {
			t.Errorf("got files %q, want %q", got, want)
		}
		if d := time.Since(start); d != 4*time.Second {
			t.Errorf("channel closed after %v, want 4s (when the deepest folder was listed)", d)
		}
		if n := len(l.listed); n != 1+4+16+1 {
			t.Errorf("listed %d folders, want 22", n)
		}
	})
}

// A wide, deep tree with a small limit: never more than limit listings at
// once, and limit side by side whenever there are enough folders waiting.
func TestWalkRespectsLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var files []string
		for i := range 4 {
			files = append(files, fmt.Sprintf("r/%d/f%d", i, i), fmt.Sprintf("r/%d/sub/g%d", i, i))
		}
		l := &lister{tree: bucketOf(files...)}
		start := time.Now()
		var got []string
		for f := range Walk("r", l.list, 2) {
			got = append(got, f)
		}
		slices.Sort(got)
		slices.Sort(files)
		if !slices.Equal(got, files) {
			t.Errorf("got files %q, want %q", got, files)
		}
		if l.most != 2 {
			t.Errorf("up to %d listings ran at once, want 2 (limit 2, with more folders waiting)", l.most)
		}
		// 1 root listing, then 8 more, 2 at a time.
		if d := time.Since(start); d != 5*time.Second {
			t.Errorf("channel closed after %v, want 5s (1 root listing, then 8 more, 2 at a time)", d)
		}
	})
}

func TestWalkLimitOneDeepChain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := &lister{tree: bucketOf("r/a/b/c/d/e/file")}
		var got []string
		for f := range Walk("r", l.list, 1) {
			got = append(got, f)
		}
		if want := []string{"r/a/b/c/d/e/file"}; !slices.Equal(got, want) {
			t.Errorf("got files %q, want %q", got, want)
		}
		if l.most != 1 {
			t.Errorf("up to %d listings ran at once, want 1 (limit 1)", l.most)
		}
	})
}

func TestWalkEmptyRoot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := &lister{tree: map[string][]Entry{}}
		if f, ok := <-Walk("r", l.list, 3); ok {
			t.Fatalf("received %q from an empty bucket; the channel should be closed", f)
		}
	})
}
