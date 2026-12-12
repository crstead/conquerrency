package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type ollama struct{ o Options }

// NewOllama returns a Backend that talks to a local Ollama server's chat
// API, at OLLAMA_HOST or localhost:11434. It has no tools, and no default
// model: Options.Model must name one. Ollama keeps no conversations, so
// conq does and sends all of it each turn.
func NewOllama(o Options) Backend { return ollama{o} }

func (ollama) Name() string { return "ollama" }

func (b ollama) Turn(ctx context.Context, req Request) (Response, error) {
	resp, err := b.turn(ctx, req)
	if err != nil {
		return Response{}, fmt.Errorf("ollama: %w", err)
	}
	return resp, nil
}

// ollamaHost is the server's base URL.
func ollamaHost() string {
	h := strings.TrimRight(os.Getenv("OLLAMA_HOST"), "/")
	switch {
	case h == "":
		return "http://127.0.0.1:11434"
	case !strings.Contains(h, "://"):
		return "http://" + h
	}
	return h
}

func (b ollama) turn(ctx context.Context, req Request) (Response, error) {
	if b.o.Model == "" {
		return Response{}, errors.New("no model: set tutor.model in the config, e.g. model = \"qwen3\"")
	}
	if err := workDir(b.o); err != nil {
		return Response{}, err
	}
	t, err := openTranscript(b.o, req)
	if err != nil {
		return Response{}, err
	}
	t.Messages = append(t.Messages, message{"user", req.Prompt})
	msgs := t.Messages
	if t.System != "" {
		msgs = append([]message{{"system", t.System}}, msgs...)
	}
	body := map[string]any{"model": b.o.Model, "messages": msgs, "stream": false}
	if len(req.Schema) > 0 {
		if !json.Valid(req.Schema) {
			return Response{}, errors.New("invalid schema")
		}
		body["format"] = json.RawMessage(req.Schema)
	}
	in, err := json.Marshal(body)
	if err != nil {
		return Response{}, err
	}
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, ollamaHost()+"/api/chat", bytes.NewReader(in))
	if err != nil {
		return Response{}, err
	}
	hreq.Header.Set("Content-Type", "application/json")
	hresp, err := http.DefaultClient.Do(hreq)
	if err != nil {
		if ctx.Err() != nil {
			return Response{}, ctx.Err()
		}
		return Response{}, fmt.Errorf("%w (is `ollama serve` running?)", err)
	}
	defer func() { _ = hresp.Body.Close() }()
	raw, err := io.ReadAll(hresp.Body)
	if err != nil {
		return Response{}, err
	}
	var out struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Error string `json:"error"`
	}
	parsed := json.Unmarshal(raw, &out) == nil
	switch {
	case parsed && out.Error != "":
		return Response{}, errors.New(out.Error)
	case hresp.StatusCode != http.StatusOK:
		return Response{}, fmt.Errorf("%s: %s", hresp.Status, strings.TrimSpace(string(raw)))
	case !parsed:
		return Response{}, errors.New("unparseable reply")
	}
	text := strings.TrimSpace(out.Message.Content)
	if len(req.Schema) > 0 && text != "" {
		if text, err = jsonReply(text); err != nil {
			return Response{}, err
		}
	}
	if text == "" {
		return Response{}, errors.New("no reply produced")
	}
	t.Messages = append(t.Messages, message{"assistant", text})
	if err := t.save(b.o); err != nil {
		return Response{}, fmt.Errorf("save the conversation: %w", err)
	}
	return Response{Session: t.ID, Text: text}, nil
}
