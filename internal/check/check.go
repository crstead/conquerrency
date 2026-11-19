// Package check runs the Standard checks and Bespoke tests against a set of
// Go source files, and runs subject code for /run.
//
// Every check runs in a fresh temporary module with go.uber.org/goleak and
// golang.org/x/sync/errgroup vendored in, so it works offline and the
// learner's workspace is never modified.
package check

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed all:_vendor
var vendorFS embed.FS

// Defaults for the Standard checks.
const (
	DefaultCPU     = "1,2,4"
	DefaultCount   = 5
	DefaultTimeout = 10 * time.Second
)

// leakFile is injected into every check so goleak verifies that no
// goroutines outlive the tests.
const leakFile = "zz_conq_leak_test.go"

// Settings controls how often and how long the tests run.
type Settings struct {
	CPU     string        // passed to -cpu; varies GOMAXPROCS between runs
	Count   int           // passed to -count
	Timeout time.Duration // passed to -timeout; covers the whole test binary
}

// WithDefaults fills in zero fields with the package defaults.
func (s Settings) WithDefaults() Settings {
	if s.CPU == "" {
		s.CPU = DefaultCPU
	}
	if s.Count == 0 {
		s.Count = DefaultCount
	}
	if s.Timeout == 0 {
		s.Timeout = DefaultTimeout
	}
	return s
}

// Problem is a kind of failure the checks can detect.
type Problem string

const (
	Race     Problem = "race"
	Leak     Problem = "leak"
	Deadlock Problem = "deadlock"
)

// Outcome is the structured result of one check.
type Outcome struct {
	Passed       bool
	CompileError string   // non-empty if the code didn't build
	FailedTests  []string // names of failed tests, deduplicated
	Races        int      // number of race reports
	Leaked       bool     // goroutines outlived the tests
	Deadlocked   bool     // timed out, or the runtime detected a deadlock
	Output       string   // all test output, for display
	Duration     time.Duration
}

// Has reports whether the outcome shows the given problem.
func (o *Outcome) Has(p Problem) bool {
	switch p {
	case Race:
		return o.Races > 0
	case Leak:
		return o.Leaked
	case Deadlock:
		return o.Deadlocked
	}
	return false
}

// Summary is a short human-readable description of the outcome.
func (o *Outcome) Summary() string {
	if o.CompileError != "" {
		return "build failed"
	}
	if o.Passed {
		return fmt.Sprintf("all checks passed (%s)", o.Duration.Round(100*time.Millisecond))
	}
	var parts []string
	if o.Races > 0 {
		parts = append(parts, fmt.Sprintf("%d data race report(s)", o.Races))
	}
	if o.Deadlocked {
		parts = append(parts, "deadlock or timeout")
	}
	if o.Leaked {
		parts = append(parts, "leaked goroutines")
	}
	if len(o.FailedTests) > 0 {
		parts = append(parts, "failed: "+strings.Join(o.FailedTests, ", "))
	}
	if len(parts) == 0 {
		parts = append(parts, "tests failed")
	}
	return strings.Join(parts, "; ")
}

// Files maps slash-separated relative paths to file contents.
type Files map[string][]byte

// Merge returns a new Files with the files of each overlay applied in order.
func Merge(base Files, overlays ...Files) Files {
	out := Files{}
	for _, fs := range append([]Files{base}, overlays...) {
		for name, data := range fs {
			out[name] = data
		}
	}
	return out
}

// Run runs the tests in files under the Standard checks.
func Run(ctx context.Context, files Files, s Settings) (*Outcome, error) {
	s = s.WithDefaults()
	pkg, err := packageName(files)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "conq-check-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	withLeak := Merge(files, Files{leakFile: []byte(leakTestSource(pkg))})
	if err := writeModule(dir, withLeak); err != nil {
		return nil, err
	}

	// The test binary enforces s.Timeout itself; this outer limit only
	// covers compilation and a hung toolchain.
	ctx, cancel := context.WithTimeout(ctx, s.Timeout+2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-json", "-race",
		"-cpu="+s.CPU, fmt.Sprintf("-count=%d", s.Count),
		"-timeout="+s.Timeout.String(), ".")
	cmd.Dir = dir
	cmd.Env = goEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	start := time.Now()
	runErr := cmd.Run()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("go test did not finish: %w", ctx.Err())
	}
	var exitErr *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exitErr) {
		return nil, fmt.Errorf("running go test: %w", runErr)
	}
	o := parse(stdout.Bytes(), stderr.String())
	o.Duration = time.Since(start)
	o.Passed = runErr == nil && o.CompileError == "" && len(o.FailedTests) == 0 &&
		o.Races == 0 && !o.Leaked && !o.Deadlocked
	return o, nil
}

// RunProgram builds the main package in files and runs it, streaming its
// combined output to w. With race set, it's built with the race detector
// (which disables the runtime's "all goroutines are asleep" detection, so a
// deadlocked program then runs until the timeout). It returns the build or
// program error (e.g. a non-zero exit), if any.
func RunProgram(ctx context.Context, files Files, race bool, timeout time.Duration, w io.Writer) error {
	dir, err := os.MkdirTemp("", "conq-run-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := writeModule(dir, files); err != nil {
		return err
	}
	bin := filepath.Join(dir, "program")
	args := []string{"build", "-o", bin}
	if race {
		args = append(args, "-race")
	}
	build := exec.CommandContext(ctx, "go", append(args, ".")...)
	build.Dir = dir
	build.Env = goEnv()
	if out, err := build.CombinedOutput(); err != nil {
		w.Write(out)
		return fmt.Errorf("build failed: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = w, w
	cmd.WaitDelay = time.Second
	err = cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("stopped after %s (still running: blocked or slow)", timeout)
	}
	return err
}

// Build compiles the packages in files, without running anything.
func Build(ctx context.Context, files Files) error {
	dir, err := os.MkdirTemp("", "conq-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := writeModule(dir, files); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "go", "build", "./...")
	cmd.Dir = dir
	cmd.Env = goEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w\n%s", err, out)
	}
	return nil
}

// goEnv keeps checks offline and independent of the user's go.work.
func goEnv() []string {
	return append(os.Environ(),
		"GOFLAGS=-mod=vendor",
		"GOWORK=off",
		"GOPROXY=off",
		"GOTOOLCHAIN=local",
	)
}

// ModulePath is the module path of every workspace and check module.
const ModulePath = "exercise"

// GoMod is the go.mod written into workspaces and check modules.
const GoMod = "module " + ModulePath + "\n\ngo 1.26\n"

// Requires lists the vendored modules; with it, GoMod matches the vendor
// directory's modules.txt.
const Requires = "\nrequire (\n\tgo.uber.org/goleak v1.3.0\n\tgolang.org/x/sync v0.22.0\n)\n"

// VendorDir is where WriteVendor puts the vendored modules.
const VendorDir = "vendor"

// UsesVendored reports whether any Go file imports a vendored module other
// than the leak checker, so a workspace needs the vendor directory for
// editors to resolve it.
func UsesVendored(files Files) bool {
	for name, data := range files {
		if strings.HasSuffix(name, ".go") && strings.Contains(string(data), `"golang.org/x/sync/`) {
			return true
		}
	}
	return false
}

func writeModule(dir string, files Files) error {
	all := Merge(files, Files{"go.mod": []byte(GoMod + Requires)})
	delete(all, "go.sum")
	if err := WriteFiles(dir, all); err != nil {
		return err
	}
	return WriteVendor(dir)
}

// WriteVendor writes the vendored modules into dir/vendor.
func WriteVendor(dir string) error {
	return fs.WalkDir(vendorFS, "_vendor", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := vendorFS.ReadFile(p)
		if err != nil {
			return err
		}
		dst := filepath.Join(dir, VendorDir, filepath.FromSlash(strings.TrimPrefix(p, "_vendor/")))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
}

// WriteFiles writes files under dir, creating directories as needed.
func WriteFiles(dir string, files Files) error {
	for name, data := range files {
		if !fs.ValidPath(name) {
			return fmt.Errorf("invalid file path %q", name)
		}
		dst := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// ReadFiles reads every regular file under dir, skipping hidden entries.
func ReadFiles(dir string) (Files, error) {
	out := Files{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != dir && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = data
		return nil
	})
	return out, err
}

// packageName returns the package of the top-level non-test Go files,
// falling back to test files (without any _test suffix).
func packageName(files Files) (string, error) {
	var names []string
	for name := range files {
		if path.Dir(name) == "." && strings.HasSuffix(name, ".go") {
			names = append(names, name)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		// Non-test files first.
		ti, tj := strings.HasSuffix(names[i], "_test.go"), strings.HasSuffix(names[j], "_test.go")
		if ti != tj {
			return !ti
		}
		return names[i] < names[j]
	})
	for _, name := range names {
		f, err := parser.ParseFile(token.NewFileSet(), name, files[name], parser.PackageClauseOnly)
		if err != nil {
			continue
		}
		return strings.TrimSuffix(f.Name.Name, "_test"), nil
	}
	return "", errors.New("no Go files with a valid package clause")
}

func leakTestSource(pkg string) string {
	return `package ` + pkg + `

import (
	"testing"

	"go.uber.org/goleak"
)

// Added by conq: fails the run if any goroutine outlives the tests.
func TestMain(m *testing.M) { goleak.VerifyTestMain(m) }
`
}

type testEvent struct {
	Action string
	Test   string
	Output string
}

// parse turns go test -json output into an Outcome.
func parse(stdout []byte, stderr string) *Outcome {
	o := &Outcome{}
	var out strings.Builder
	failed := map[string]bool{}
	buildFailed := false
	dec := json.NewDecoder(bytes.NewReader(stdout))
	for {
		var ev testEvent
		if err := dec.Decode(&ev); err != nil {
			if err != io.EOF {
				// Not JSON (shouldn't happen); keep the raw text.
				out.Write(stdout[dec.InputOffset():])
			}
			break
		}
		switch ev.Action {
		case "output", "build-output":
			out.WriteString(ev.Output)
		case "build-fail":
			buildFailed = true
		case "fail":
			if ev.Test != "" && !failed[ev.Test] {
				failed[ev.Test] = true
				o.FailedTests = append(o.FailedTests, ev.Test)
			}
		}
	}
	out.WriteString(stderr)
	text := out.String()
	o.Output = text

	if buildFailed || strings.Contains(text, "[build failed]") || strings.Contains(text, "[setup failed]") {
		o.CompileError = text
		return o
	}
	o.Races = strings.Count(text, "WARNING: DATA RACE")
	o.Leaked = strings.Contains(text, "found unexpected goroutines") ||
		strings.Contains(text, "blocked goroutines remain")
	o.Deadlocked = strings.Contains(text, "panic: test timed out") ||
		strings.Contains(text, "all goroutines are asleep - deadlock") ||
		strings.Contains(text, "all goroutines in bubble are blocked")
	return o
}
