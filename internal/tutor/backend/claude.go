package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

type claude struct{ o Options }

// NewClaude returns a Backend that runs `claude -p` with no tools, no MCP
// servers and no user/project settings (so no CLAUDE.md, memory or hooks).
func NewClaude(o Options) Backend { return claude{o} }

func (claude) Name() string { return "claude" }

func (c claude) Turn(ctx context.Context, req Request) (Response, error) {
	resp, err := c.turn(ctx, req)
	if err != nil {
		return Response{}, fmt.Errorf("claude: %w", err)
	}
	return resp, nil
}

func (c claude) turn(ctx context.Context, req Request) (Response, error) {
	// --system-prompt is passed on resume too: claude records the prompt
	// on a conversation's first request and reuses that record, so the
	// repeat is harmless and keeps the default prompt from ever applying.
	args := []string{
		"-p", "--output-format", "json",
		"--system-prompt", req.System,
		"--tools", "",
		"--strict-mcp-config",
		"--setting-sources", "",
	}
	if c.o.Model != "" {
		args = append(args, "--model", c.o.Model)
	}
	if req.Session != "" {
		args = append(args, "--resume", req.Session)
	}
	if len(req.Schema) > 0 {
		var buf bytes.Buffer
		if err := json.Compact(&buf, req.Schema); err != nil {
			return Response{}, fmt.Errorf("invalid schema: %w", err)
		}
		args = append(args, "--json-schema", buf.String())
	}

	res, err := run(ctx, c.o, "claude", args, req.Prompt)
	if err != nil {
		return Response{}, err
	}
	var out struct {
		SessionID        string          `json:"session_id"`
		Result           string          `json:"result"`
		IsError          bool            `json:"is_error"`
		Subtype          string          `json:"subtype"`
		StructuredOutput json.RawMessage `json:"structured_output"`
	}
	parsed := json.Unmarshal(bytes.TrimSpace(res.stdout), &out) == nil
	switch {
	case parsed && out.IsError:
		return Response{}, errors.New(withStderr(orDefault(out.Result, out.Subtype, "error result"), res.stderr))
	case res.exitErr != nil:
		return Response{}, errors.New(withStderr(res.exitErr.Error(), res.stderr))
	case !parsed:
		return Response{}, errors.New(withStderr("unparseable output", res.stderr))
	}

	text := out.Result
	if len(req.Schema) > 0 {
		so := bytes.TrimSpace(out.StructuredOutput)
		if len(so) == 0 || bytes.Equal(so, []byte("null")) {
			return Response{}, errors.New(withStderr("no structured output produced", res.stderr))
		}
		var buf bytes.Buffer
		if err := json.Compact(&buf, so); err != nil {
			return Response{}, fmt.Errorf("invalid structured output: %w", err)
		}
		text = buf.String()
	}
	if text == "" {
		return Response{}, errors.New(withStderr("no reply produced", res.stderr))
	}
	session := out.SessionID
	if session == "" {
		session = req.Session
	}
	return Response{Session: session, Text: text}, nil
}
