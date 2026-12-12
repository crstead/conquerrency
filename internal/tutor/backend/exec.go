package backend

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Options configures a backend.
type Options struct {
	Model string // "" = the backend's own default (ollama has none)
	Dir   string // a stable, empty working directory (created if missing); calls run there
	Path  string // executable; "" = look up the backend's own name on PATH
}

// onPath reports whether the named executable is on PATH.
func onPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// waitDelay bounds how long Turn waits for the CLI's output pipes to close
// after ctx is cancelled and the process has been killed.
const waitDelay = 3 * time.Second

// stderrTailBytes is how much of the CLI's stderr an error message carries.
const stderrTailBytes = 1500

// result is the outcome of one CLI process.
type result struct {
	stdout  []byte
	stderr  []byte
	exitErr error // non-nil when the process failed to start or exited non-zero
}

// run executes the CLI in o.Dir (created if missing) with stdin as input
// and env added to the environment. It returns an error only when ctx
// ended or the process could not be set up; a non-zero exit is reported in
// result.exitErr so callers can still parse what the CLI printed.
func run(ctx context.Context, o Options, defaultName string, args []string, stdin string, env ...string) (result, error) {
	if err := workDir(o); err != nil {
		return result{}, err
	}
	path := o.Path
	if path == "" {
		path = defaultName
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = o.Dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.WaitDelay = waitDelay
	err := cmd.Run()
	if ctx.Err() != nil {
		return result{}, ctx.Err()
	}
	return result{stdout: stdout.Bytes(), stderr: stderr.Bytes(), exitErr: err}, nil
}

// workDir creates o.Dir if it's missing.
func workDir(o Options) error {
	if o.Dir == "" {
		return errors.New("no working directory configured")
	}
	if err := os.MkdirAll(o.Dir, 0o700); err != nil {
		return fmt.Errorf("create working directory: %w", err)
	}
	return nil
}

// withStderr appends a trimmed tail of stderr to msg, when there is any.
func withStderr(msg string, stderr []byte) string {
	s := strings.TrimSpace(string(stderr))
	if s == "" {
		return msg
	}
	if len(s) > stderrTailBytes {
		s = "…" + s[len(s)-stderrTailBytes:]
	}
	return msg + "\nstderr: " + s
}
