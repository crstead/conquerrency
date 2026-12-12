package backend_test

import (
	"context"
	"strings"
	"testing"

	"github.com/crstead/conquerrency/internal/tutor/backend"
)

// Gemini's instructions go in GEMINI_SYSTEM_MD, the prompt on stdin, and
// conq keeps the conversation, sending all of it on the next turn.
func TestGeminiConversation(t *testing.T) {
	o, rec := setup(t, "gemini", fake{stdout: `{"session_id":"g-1","response":"hello","stats":{}}`}, "flash")
	b := backend.NewGemini(o)
	if b.Name() != "gemini" {
		t.Errorf("Name = %q", b.Name())
	}
	first, err := b.Turn(context.Background(), backend.Request{System: "SYS", Prompt: "FIRST"})
	if err != nil {
		t.Fatal(err)
	}
	if first.Text != "hello" || first.Session == "" || first.Session == "g-1" {
		t.Errorf("resp = %+v, want conq's own conversation id", first)
	}
	r := rec()
	if r.System != "SYS" || r.Stdin != "FIRST" || r.Cwd == "" {
		t.Errorf("record = %+v", r)
	}
	if !hasSeq(r.Args, "--output-format", "json") || !hasSeq(r.Args, "--approval-mode", "default") || !hasSeq(r.Args, "--model", "flash") {
		t.Errorf("args = %q", r.Args)
	}

	second, err := b.Turn(context.Background(), backend.Request{Session: first.Session, System: "IGNORED", Prompt: "SECOND"})
	if err != nil {
		t.Fatal(err)
	}
	if second.Session != first.Session {
		t.Errorf("session = %q, want %q", second.Session, first.Session)
	}
	r = rec()
	if r.System != "SYS" {
		t.Errorf("system = %q, want the conversation's own", r.System)
	}
	for _, want := range []string{"<user>\nFIRST\n</user>", "<assistant>\nhello\n</assistant>", "Reply to this message:\n\nSECOND"} {
		if !strings.Contains(r.Stdin, want) {
			t.Errorf("stdin lacks %q:\n%s", want, r.Stdin)
		}
	}
	if strings.HasSuffix(r.Stdin, "SECOND") == false {
		t.Errorf("stdin should end with the new message:\n%s", r.Stdin)
	}
}

// With a Schema, the prompt asks for JSON and the reply's JSON is taken
// out of any fence around it.
func TestGeminiSchema(t *testing.T) {
	o, rec := setup(t, "gemini", fake{stdout: `{"response":"Here:\n` + "```json" + `\n{ \"word\": \"hi\" }\n` + "```" + `"}`}, "")
	resp, err := backend.NewGemini(o).Turn(context.Background(), backend.Request{System: "S", Prompt: "P", Schema: []byte(schema)})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != `{"word":"hi"}` {
		t.Errorf("text = %q", resp.Text)
	}
	r := rec()
	if !strings.Contains(r.Stdin, `{"type":"object","properties":{"word":{"type":"string"}},"required":["word"]}`) {
		t.Errorf("stdin lacks the schema:\n%s", r.Stdin)
	}
	for _, a := range r.Args {
		if a == "--model" {
			t.Errorf("args = %q, want no --model when unset", r.Args)
		}
	}
}

func TestGeminiErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		f    fake
		req  backend.Request
		want string
	}{
		{"error object", fake{stdout: `{"error":{"type":"ApiError","message":"quota exceeded"}}`, exit: 1}, backend.Request{Prompt: "p"}, "quota exceeded"},
		{"exit without JSON", fake{stderr: "boom", exit: 42}, backend.Request{Prompt: "p"}, "boom"},
		{"empty reply", fake{stdout: `{"response":""}`}, backend.Request{Prompt: "p"}, "no reply"},
		{"no JSON for a schema", fake{stdout: `{"response":"sorry"}`}, backend.Request{Prompt: "p", Schema: []byte(schema)}, "no JSON object"},
		{"unknown conversation", fake{stdout: `{"response":"x"}`}, backend.Request{Session: "0123456789abcdef0123456789abcdef", Prompt: "p"}, "can't continue"},
		{"bad conversation id", fake{stdout: `{"response":"x"}`}, backend.Request{Session: "../x", Prompt: "p"}, "unknown conversation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o, _ := setup(t, "gemini", tc.f, "")
			_, err := backend.NewGemini(o).Turn(context.Background(), tc.req)
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.HasPrefix(err.Error(), "gemini: ") {
				t.Errorf("err = %v, want gemini: …%s…", err, tc.want)
			}
		})
	}
}
