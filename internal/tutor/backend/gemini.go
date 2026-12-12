package backend

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type gemini struct{ o Options }

// NewGemini returns a Backend that runs Gemini CLI headless, with conq's
// instructions in place of its own system prompt (GEMINI_SYSTEM_MD), so
// none of its tools are described to the model, in an empty directory.
// Its resume isn't documented for headless use, so conq keeps the
// conversation and sends all of it each turn. It has no flag for a JSON
// Schema: the prompt asks for JSON matching it, and the reply is checked.
func NewGemini(o Options) Backend { return gemini{o} }

func (gemini) Name() string { return "gemini" }

func (g gemini) Turn(ctx context.Context, req Request) (Response, error) {
	resp, err := g.turn(ctx, req)
	if err != nil {
		return Response{}, fmt.Errorf("gemini: %w", err)
	}
	return resp, nil
}

func (g gemini) turn(ctx context.Context, req Request) (Response, error) {
	if err := workDir(g.o); err != nil {
		return Response{}, err
	}
	t, err := openTranscript(g.o, req)
	if err != nil {
		return Response{}, err
	}
	prompt, err := withSchema(req.Prompt, req.Schema)
	if err != nil {
		return Response{}, err
	}
	t.Messages = append(t.Messages, message{"user", prompt})
	system, err := g.systemFile(t.System)
	if err != nil {
		return Response{}, err
	}
	args := []string{"--output-format", "json", "--approval-mode", "default"}
	if g.o.Model != "" {
		args = append(args, "--model", g.o.Model)
	}
	// With stdin not a terminal, gemini runs headless and reads the prompt
	// from it.
	body := t
	body.System = ""
	res, err := run(ctx, g.o, "gemini", args, body.flatten(), "GEMINI_SYSTEM_MD="+system)
	if err != nil {
		return Response{}, err
	}
	var out struct {
		Response string `json:"response"`
		Error    *struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	parsed := json.Unmarshal(bytes.TrimSpace(res.stdout), &out) == nil
	switch {
	case parsed && out.Error != nil:
		return Response{}, errors.New(withStderr(orDefault(out.Error.Message, out.Error.Type, "error result"), res.stderr))
	case res.exitErr != nil:
		return Response{}, errors.New(withStderr(res.exitErr.Error(), res.stderr))
	case !parsed:
		return Response{}, errors.New(withStderr("unparseable output", res.stderr))
	case out.Response == "":
		return Response{}, errors.New(withStderr("no reply produced", res.stderr))
	}
	text := out.Response
	if len(req.Schema) > 0 {
		if text, err = jsonReply(text); err != nil {
			return Response{}, err
		}
	}
	t.Messages = append(t.Messages, message{"assistant", text})
	if err := t.save(g.o); err != nil {
		return Response{}, fmt.Errorf("save the conversation: %w", err)
	}
	return Response{Session: t.ID, Text: text}, nil
}

// systemFile writes the instructions where GEMINI_SYSTEM_MD can point,
// named by their content so conversations with different ones don't
// clash, and returns its absolute path.
func (g gemini) systemFile(system string) (string, error) {
	sum := sha256.Sum256([]byte(system))
	dir, err := filepath.Abs(filepath.Join(g.o.Dir, "system"))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, hex.EncodeToString(sum[:8])+".md")
	if err := os.WriteFile(path, []byte(system), 0o600); err != nil {
		return "", fmt.Errorf("write the instructions: %w", err)
	}
	return path, nil
}
