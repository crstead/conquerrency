package backend_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/crstead/conquerrency/internal/tutor/backend"
)

// The test binary doubles as a fake codex/claude: when CONQ_FAKE_CLI is
// set it records its invocation to CONQ_FAKE_RECORD, prints canned output
// and exits with CONQ_FAKE_EXIT.
func TestMain(m *testing.M) {
	if os.Getenv("CONQ_FAKE_CLI") != "" {
		os.Exit(fakeCLI())
	}
	os.Exit(m.Run())
}

type record struct {
	Args   []string
	Stdin  string
	Cwd    string
	Schema string // contents of the --output-schema file, read while running
	System string // contents of the GEMINI_SYSTEM_MD file, read while running
}

func fakeCLI() int {
	in, _ := io.ReadAll(os.Stdin)
	cwd, _ := os.Getwd()
	r := record{Args: os.Args[1:], Stdin: string(in), Cwd: cwd}
	if i := slices.Index(r.Args, "--output-schema"); i >= 0 && i+1 < len(r.Args) {
		b, _ := os.ReadFile(r.Args[i+1])
		r.Schema = string(b)
	}
	if p := os.Getenv("GEMINI_SYSTEM_MD"); p != "" {
		b, _ := os.ReadFile(p)
		r.System = string(b)
	}
	b, _ := json.Marshal(r)
	_ = os.WriteFile(os.Getenv("CONQ_FAKE_RECORD"), b, 0o600)
	if d, err := time.ParseDuration(os.Getenv("CONQ_FAKE_SLEEP")); err == nil {
		time.Sleep(d)
	}
	os.Stdout.WriteString(os.Getenv("CONQ_FAKE_STDOUT"))
	os.Stderr.WriteString(os.Getenv("CONQ_FAKE_STDERR"))
	code, _ := strconv.Atoi(os.Getenv("CONQ_FAKE_EXIT"))
	return code
}

type fake struct {
	stdout, stderr string
	exit           int
	sleep          time.Duration
}

// setup configures the fake and returns Options pointing at it plus a
// function that reads back what the fake recorded.
func setup(t *testing.T, name string, f fake, model string) (backend.Options, func() record) {
	t.Helper()
	tmp := t.TempDir()
	recPath := filepath.Join(tmp, "record.json")
	t.Setenv("CONQ_FAKE_CLI", name)
	t.Setenv("CONQ_FAKE_RECORD", recPath)
	t.Setenv("CONQ_FAKE_STDOUT", f.stdout)
	t.Setenv("CONQ_FAKE_STDERR", f.stderr)
	t.Setenv("CONQ_FAKE_EXIT", strconv.Itoa(f.exit))
	t.Setenv("CONQ_FAKE_SLEEP", f.sleep.String())
	t.Setenv("GORACE", "atexit_sleep_ms=0") // the race runtime otherwise pauses 1s on exit
	o := backend.Options{Model: model, Dir: filepath.Join(tmp, "work", "dir"), Path: os.Args[0]}
	return o, func() record {
		t.Helper()
		b, err := os.ReadFile(recPath)
		if err != nil {
			t.Fatalf("fake was not run: %v", err)
		}
		var r record
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
}

// hasSeq reports whether want appears contiguously in args.
func hasSeq(args []string, want ...string) bool {
	for i := 0; i+len(want) <= len(args); i++ {
		if slices.Equal(args[i:i+len(want)], want) {
			return true
		}
	}
	return false
}

const schema = `{"type":"object","properties":{"word":{"type":"string"}},"required":["word"]}`

const codexOK = `{"type":"thread.started","thread_id":"T-1"}
{"type":"turn.started"}
{"type":"item.completed","item":{"id":"item_0","type":"error","message":"Model metadata not found"}}
{"type":"item.completed","item":{"id":"item_1","type":"agent_message","text":"first"}}
{"type":"item.completed","item":{"id":"item_2","type":"agent_message","text":"last"}}
{"type":"turn.completed","usage":{"input_tokens":10}}
`

func TestCodexNewConversation(t *testing.T) {
	o, rec := setup(t, "codex", fake{stdout: codexOK}, "gpt-x")
	b := backend.NewCodex(o)
	if b.Name() != "codex" {
		t.Errorf("Name = %q", b.Name())
	}
	resp, err := b.Turn(context.Background(), backend.Request{System: "SYS", Prompt: "PROMPT", Schema: []byte(schema)})
	if err != nil {
		t.Fatal(err)
	}
	if resp != (backend.Response{Session: "T-1", Text: "last"}) {
		t.Errorf("resp = %+v", resp)
	}
	r := rec()
	if r.Stdin != "SYS\n\nPROMPT" {
		t.Errorf("stdin = %q", r.Stdin)
	}
	if r.Schema != schema {
		t.Errorf("schema file = %q", r.Schema)
	}
	if r.Cwd != o.Dir {
		t.Errorf("cwd = %q, want %q", r.Cwd, o.Dir)
	}
	for _, seq := range [][]string{
		{"exec", "--json", "-s", "read-only", "--skip-git-repo-check", "-C", o.Dir},
		{"-m", "gpt-x"},
	} {
		if !hasSeq(r.Args, seq...) {
			t.Errorf("args %q lack %q", r.Args, seq)
		}
	}
	if r.Args[len(r.Args)-1] != "-" {
		t.Errorf("last arg = %q, want -", r.Args[len(r.Args)-1])
	}
	if slices.Contains(r.Args, "resume") || slices.Contains(r.Args, "--ephemeral") {
		t.Errorf("unexpected args %q", r.Args)
	}
	schemaFile := r.Args[slices.Index(r.Args, "--output-schema")+1]
	if _, err := os.Stat(schemaFile); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("schema file %s not removed: %v", schemaFile, err)
	}
}

func TestCodexResume(t *testing.T) {
	out := `{"type":"turn.started"}
{"type":"item.completed","item":{"id":"item_0","type":"agent_message","text":"again"}}
`
	o, rec := setup(t, "codex", fake{stdout: out}, "")
	resp, err := backend.NewCodex(o).Turn(context.Background(), backend.Request{Session: "T-9", System: "SYS", Prompt: "MORE"})
	if err != nil {
		t.Fatal(err)
	}
	if resp != (backend.Response{Session: "T-9", Text: "again"}) {
		t.Errorf("resp = %+v", resp)
	}
	r := rec()
	if r.Stdin != "MORE" {
		t.Errorf("stdin = %q", r.Stdin)
	}
	if !hasSeq(r.Args, "exec", "resume", "--json", "--skip-git-repo-check", "-c", `sandbox_mode="read-only"`) {
		t.Errorf("args = %q", r.Args)
	}
	if !hasSeq(r.Args, "T-9", "-") || r.Args[len(r.Args)-1] != "-" {
		t.Errorf("args should end with session id and -: %q", r.Args)
	}
	for _, a := range []string{"-s", "-C", "-m", "--output-schema"} {
		if slices.Contains(r.Args, a) {
			t.Errorf("args %q contain %s", r.Args, a)
		}
	}
	if r.Cwd != o.Dir {
		t.Errorf("cwd = %q", r.Cwd)
	}
}

func TestCodexErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		f    fake
		want []string
	}{
		{"turn failed", fake{stdout: `{"type":"thread.started","thread_id":"T"}
{"type":"error","message":"model not supported"}
{"type":"turn.failed","error":{"message":"model not supported"}}
`, stderr: "some log", exit: 1}, []string{"model not supported", "some log"}},
		{"exit non-zero", fake{stdout: codexOK, stderr: "boom", exit: 2}, []string{"exit status 2", "boom"}},
		{"no reply", fake{stdout: `{"type":"thread.started","thread_id":"T"}` + "\n"}, []string{"no reply"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o, _ := setup(t, "codex", tc.f, "")
			_, err := backend.NewCodex(o).Turn(context.Background(), backend.Request{Prompt: "p"})
			if err == nil {
				t.Fatal("no error")
			}
			for _, w := range append(tc.want, "codex") {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
		})
	}
}

func TestClaudeNewConversation(t *testing.T) {
	out := `{"type":"result","subtype":"success","is_error":false,"session_id":"S-1","result":"hello"}`
	o, rec := setup(t, "claude", fake{stdout: out}, "opus")
	b := backend.NewClaude(o)
	if b.Name() != "claude" {
		t.Errorf("Name = %q", b.Name())
	}
	resp, err := b.Turn(context.Background(), backend.Request{System: "SYS", Prompt: "PROMPT"})
	if err != nil {
		t.Fatal(err)
	}
	if resp != (backend.Response{Session: "S-1", Text: "hello"}) {
		t.Errorf("resp = %+v", resp)
	}
	r := rec()
	if r.Stdin != "PROMPT" {
		t.Errorf("stdin = %q", r.Stdin)
	}
	if r.Cwd != o.Dir {
		t.Errorf("cwd = %q", r.Cwd)
	}
	for _, seq := range [][]string{
		{"-p"}, {"--output-format", "json"}, {"--system-prompt", "SYS"}, {"--tools", ""},
		{"--strict-mcp-config"}, {"--setting-sources", ""}, {"--model", "opus"},
	} {
		if !hasSeq(r.Args, seq...) {
			t.Errorf("args %q lack %q", r.Args, seq)
		}
	}
	for _, a := range []string{"--resume", "--json-schema", "PROMPT"} {
		if slices.Contains(r.Args, a) {
			t.Errorf("args %q contain %s", r.Args, a)
		}
	}
}

func TestClaudeResumeWithSchema(t *testing.T) {
	out := `{"type":"result","is_error":false,"session_id":"S-1","result":"","structured_output":{ "word" : "kiwi" }}`
	o, rec := setup(t, "claude", fake{stdout: out}, "")
	resp, err := backend.NewClaude(o).Turn(context.Background(), backend.Request{
		Session: "S-1", System: "SYS", Prompt: "recall",
		Schema: []byte("{\n  \"type\": \"object\"\n}"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp != (backend.Response{Session: "S-1", Text: `{"word":"kiwi"}`}) {
		t.Errorf("resp = %+v", resp)
	}
	r := rec()
	if !hasSeq(r.Args, "--resume", "S-1") || !hasSeq(r.Args, "--json-schema", `{"type":"object"}`) {
		t.Errorf("args = %q", r.Args)
	}
	if slices.Contains(r.Args, "--model") {
		t.Errorf("args %q contain --model", r.Args)
	}
}

func TestClaudeErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		f      fake
		schema string
		want   []string
	}{
		{"is_error", fake{stdout: `{"is_error":true,"session_id":"S","result":"model not found"}`, stderr: "[unrecognized_model]", exit: 1},
			"", []string{"model not found", "unrecognized_model"}},
		{"exit non-zero", fake{stderr: "No conversation found", exit: 1}, "", []string{"exit status 1", "No conversation found"}},
		{"garbage", fake{stdout: "not json"}, "", []string{"unparseable"}},
		{"no reply", fake{stdout: `{"is_error":false,"session_id":"S","result":""}`}, "", []string{"no reply"}},
		{"no structured output", fake{stdout: `{"is_error":false,"session_id":"S","result":"text"}`}, schema, []string{"no structured output"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o, _ := setup(t, "claude", tc.f, "")
			req := backend.Request{Prompt: "p"}
			if tc.schema != "" {
				req.Schema = []byte(tc.schema)
			}
			_, err := backend.NewClaude(o).Turn(context.Background(), req)
			if err == nil {
				t.Fatal("no error")
			}
			for _, w := range append(tc.want, "claude") {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
		})
	}
}

func TestCancellation(t *testing.T) {
	for _, mk := range []func(backend.Options) backend.Backend{backend.NewCodex, backend.NewClaude, backend.NewGemini} {
		o, _ := setup(t, "x", fake{stdout: codexOK, sleep: time.Minute}, "")
		b := mk(o)
		t.Run(b.Name(), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			start := time.Now()
			_, err := b.Turn(ctx, backend.Request{Prompt: "p"})
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("err = %v, want deadline exceeded", err)
			}
			if d := time.Since(start); d > 10*time.Second {
				t.Errorf("took %v", d)
			}
		})
	}
}

func TestAvailable(t *testing.T) {
	if backend.Available("conquerrency-no-such-cli") {
		t.Error("nonexistent CLI reported available")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if !backend.Available("codex") {
		t.Error("codex on PATH not reported available")
	}
}
