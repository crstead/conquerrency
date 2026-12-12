package backend_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/crstead/conquerrency/internal/tutor/backend"
)

type ollamaCall struct {
	Model    string            `json:"model"`
	Stream   bool              `json:"stream"`
	Format   json.RawMessage   `json:"format"`
	Messages []json.RawMessage `json:"messages"`
}

// fakeOllama serves /api/chat with reply and records each request.
func fakeOllama(t *testing.T, status int, reply string) (backend.Options, *[]ollamaCall) {
	t.Helper()
	var calls []ollamaCall
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var c ollamaCall
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			t.Errorf("request isn't JSON: %v", err)
		}
		calls = append(calls, c)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("OLLAMA_HOST", srv.URL)
	return backend.Options{Model: "qwen3", Dir: t.TempDir()}, &calls
}

func TestOllamaConversation(t *testing.T) {
	o, calls := fakeOllama(t, 200, `{"model":"qwen3","message":{"role":"assistant","content":"hello"},"done":true}`)
	b := backend.NewOllama(o)
	first, err := b.Turn(context.Background(), backend.Request{System: "SYS", Prompt: "FIRST"})
	if err != nil {
		t.Fatal(err)
	}
	if first.Text != "hello" || first.Session == "" {
		t.Errorf("resp = %+v", first)
	}
	if _, err := b.Turn(context.Background(), backend.Request{Session: first.Session, Prompt: "SECOND", Schema: []byte(schema)}); err == nil {
		t.Error("a reply without JSON passed a schema")
	}
	c := (*calls)[1]
	if c.Model != "qwen3" || c.Stream {
		t.Errorf("call = %+v", c)
	}
	var msgs []string
	for _, m := range c.Messages {
		msgs = append(msgs, string(m))
	}
	want := []string{`{"role":"system","content":"SYS"}`, `{"role":"user","content":"FIRST"}`, `{"role":"assistant","content":"hello"}`, `{"role":"user","content":"SECOND"}`}
	if strings.Join(msgs, "\n") != strings.Join(want, "\n") {
		t.Errorf("messages =\n%s\nwant\n%s", strings.Join(msgs, "\n"), strings.Join(want, "\n"))
	}
	if string(c.Format) != schema {
		t.Errorf("format = %s, want the schema", c.Format)
	}
}

func TestOllamaSchemaReply(t *testing.T) {
	o, _ := fakeOllama(t, 200, `{"message":{"content":" { \"word\" : \"hi\" } "},"done":true}`)
	resp, err := backend.NewOllama(o).Turn(context.Background(), backend.Request{Prompt: "p", Schema: []byte(schema)})
	if err != nil || resp.Text != `{"word":"hi"}` {
		t.Errorf("resp = %+v, err = %v", resp, err)
	}
}

func TestOllamaErrors(t *testing.T) {
	o, _ := fakeOllama(t, 404, `{"error":"model \"qwen3\" not found, try pulling it first"}`)
	if _, err := backend.NewOllama(o).Turn(context.Background(), backend.Request{Prompt: "p"}); err == nil || !strings.Contains(err.Error(), "try pulling it") {
		t.Errorf("err = %v", err)
	}
	o.Model = ""
	if _, err := backend.NewOllama(o).Turn(context.Background(), backend.Request{Prompt: "p"}); err == nil || !strings.Contains(err.Error(), "tutor.model") {
		t.Errorf("err = %v, want a pointer to tutor.model", err)
	}
	t.Setenv("OLLAMA_HOST", "127.0.0.1:1") // nothing listens there
	o.Model = "qwen3"
	if _, err := backend.NewOllama(o).Turn(context.Background(), backend.Request{Prompt: "p"}); err == nil || !strings.Contains(err.Error(), "ollama serve") {
		t.Errorf("err = %v, want a hint to start the server", err)
	}
}

func TestOllamaCancellation(t *testing.T) {
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select { // never answers
		case <-r.Context().Done():
		case <-done:
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(done) }) // first, so Close needn't wait on the handler
	t.Setenv("OLLAMA_HOST", srv.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := backend.NewOllama(backend.Options{Model: "m", Dir: t.TempDir()}).Turn(ctx, backend.Request{Prompt: "p"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want deadline exceeded", err)
	}
}

// Ollama counts as available with OLLAMA_HOST set, but is never picked
// when tutor.backend is unset, as it needs a model.
func TestOllamaAvailable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("OLLAMA_HOST", "")
	if backend.Available("ollama") {
		t.Error("available with neither the command nor OLLAMA_HOST")
	}
	t.Setenv("OLLAMA_HOST", "localhost:11434")
	if !backend.Available("ollama") {
		t.Error("not available with OLLAMA_HOST set")
	}
	k, _ := backend.Lookup("ollama")
	if k.Auto || !k.NeedsModel {
		t.Errorf("kind = %+v", k)
	}
}
