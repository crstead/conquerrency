package workspace

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/crstead/conquerrency/internal/check"
)

const errgroupCode = `package exercise

import "golang.org/x/sync/errgroup"

func Run() error {
	var g errgroup.Group
	g.Go(func() error { return nil })
	return g.Wait()
}
`

// A workspace whose code imports errgroup gets the vendor directory, so
// the go command (and so an editor) resolves the import offline, and the
// vendor directory isn't part of the learner's code.
func TestCreateVendorsErrgroup(t *testing.T) {
	root := t.TempDir()
	dir, err := Create(root, check.Files{"run.go": []byte(errgroupCode)}, State{Exercise: "eg"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "vendor", "modules.txt")); err != nil {
		t.Fatalf("no vendor/modules.txt: %v", err)
	}
	cmd := exec.Command("go", "vet", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off", "GOPROXY=off", "GOTOOLCHAIN=local")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go vet in the workspace: %v\n%s", err, out)
	}
	code, err := Code(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 1 || code["run.go"] == nil {
		names := []string{}
		for n := range code {
			names = append(names, n)
		}
		t.Errorf("Code = %v, want only run.go", names)
	}
}

// The check log is kept in the workspace but isn't the learner's code, so
// it never goes to the checks, the Tutor or the Attempt log.
func TestCheckLogIsNotCode(t *testing.T) {
	dir, err := Create(t.TempDir(), check.Files{"a.go": []byte("package exercise\n")}, State{Exercise: "logged"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := SaveCheckLog(dir, "--- FAIL: TestX\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, ".conq", "last-check.log"); p != want {
		t.Errorf("log path = %s, want %s", p, want)
	}
	if data, _ := os.ReadFile(p); string(data) != "--- FAIL: TestX\n" {
		t.Errorf("log holds %q", data)
	}
	if _, err := SaveCheckLog(dir, "again\n"); err != nil {
		t.Fatalf("overwriting the log: %v", err)
	}
	code, err := Code(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 1 || code["a.go"] == nil {
		t.Errorf("Code has %d files, want only a.go", len(code))
	}
}

// Code without vendored imports gets a bare go.mod and no vendor directory.
func TestCreatePlain(t *testing.T) {
	dir, err := Create(t.TempDir(), check.Files{"a.go": []byte("package exercise\n")}, State{Exercise: "plain"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "vendor")); !os.IsNotExist(err) {
		t.Errorf("vendor directory created for code that doesn't need it")
	}
	mod, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	if string(mod) != check.GoMod {
		t.Errorf("go.mod = %q, want %q", mod, check.GoMod)
	}
}

// Started inside the workspace, or inside one of its exercise directories,
// conq finds that workspace instead of making a new one inside it.
func TestFindFromInsideTheWorkspace(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "workspace")
	if _, err := Create(root, check.Files{"a.go": []byte("package a\n")}, State{Exercise: "ex"}); err != nil {
		t.Fatal(err)
	}
	for _, cwd := range []string{base, root, filepath.Join(root, "ex")} {
		if got := Find(cwd); got != root {
			t.Errorf("Find(%s) = %s, want %s", cwd, got, root)
		}
	}
}

// With no workspace above it, the workspace is ./workspace.
func TestFindDefault(t *testing.T) {
	cwd := t.TempDir()
	if got, want := Find(cwd), filepath.Join(cwd, "workspace"); got != want {
		t.Errorf("Find = %s, want %s", got, want)
	}
}

// A workspace made before the marker existed is found while it has an
// Attempt in progress, and Mark makes it findable for good.
func TestFindUnmarkedWorkspace(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "workspace")
	if _, err := Create(root, check.Files{"a.go": []byte("package a\n")}, State{Exercise: "ex"}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, markerFile)); err != nil {
		t.Fatal(err)
	}
	if got := Find(filepath.Join(root, "ex")); got != root {
		t.Errorf("unmarked, with an Attempt: Find = %s, want %s", got, root)
	}
	if err := Mark(root); err != nil {
		t.Fatal(err)
	}
	if err := Remove(filepath.Join(root, "ex")); err != nil {
		t.Fatal(err)
	}
	if got := Find(root); got != root {
		t.Errorf("marked, empty: Find = %s, want %s", got, root)
	}
}

// A paused Attempt isn't the one in progress: Active passes over it and
// Paused finds it, each with its own state.
func TestActiveAndPaused(t *testing.T) {
	root := t.TempDir()
	files := check.Files{"main.go": []byte("package main\n")}
	if _, err := Create(root, files, State{Exercise: "a-paused", Paused: true, Scheduled: true}); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, err := Active(root); err != nil || ok {
		t.Fatalf("Active found the paused Attempt (ok %v, err %v)", ok, err)
	}
	if _, err := Create(root, files, State{Drill: "b-rep"}); err != nil {
		t.Fatal(err)
	}
	if _, st, ok, err := Active(root); err != nil || !ok || st.Drill != "b-rep" || st.Exercise != "" {
		t.Errorf("Active = %+v, %v, %v; want the Rep alone", st, ok, err)
	}
	if _, st, ok, err := Paused(root); err != nil || !ok || st.Exercise != "a-paused" || st.Drill != "" {
		t.Errorf("Paused = %+v, %v, %v; want the paused Attempt alone", st, ok, err)
	}
}
