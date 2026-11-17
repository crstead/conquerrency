package backend

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type codex struct{ o Options }

// NewCodex returns a Backend that runs `codex exec` in read-only mode.
func NewCodex(o Options) Backend { return codex{o} }

func (codex) Name() string { return "codex" }

func (c codex) Turn(ctx context.Context, req Request) (Response, error) {
	resp, err := c.turn(ctx, req)
	if err != nil {
		return Response{}, fmt.Errorf("codex: %w", err)
	}
	return resp, nil
}

func (c codex) turn(ctx context.Context, req Request) (Response, error) {
	var args []string
	stdin := req.Prompt
	if req.Session == "" {
		// codex has no system-prompt flag, so the instructions lead the
		// first message.
		args = []string{"exec", "--json", "-s", "read-only", "--skip-git-repo-check", "-C", c.o.Dir}
		if req.System != "" {
			stdin = req.System + "\n\n" + req.Prompt
		}
	} else {
		// resume has no -s/-C; the sandbox goes through config and the
		// directory through cmd.Dir.
		args = []string{"exec", "resume", "--json", "--skip-git-repo-check", "-c", `sandbox_mode="read-only"`}
	}
	if c.o.Model != "" {
		args = append(args, "-m", c.o.Model)
	}
	if len(req.Schema) > 0 {
		f, err := os.CreateTemp("", "conquerrency-schema-*.json")
		if err != nil {
			return Response{}, fmt.Errorf("write schema: %w", err)
		}
		defer os.Remove(f.Name())
		_, werr := f.Write(req.Schema)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			return Response{}, fmt.Errorf("write schema: %w", werr)
		}
		args = append(args, "--output-schema", f.Name())
	}
	if req.Session != "" {
		args = append(args, req.Session)
	}
	args = append(args, "-")

	res, err := run(ctx, c.o, "codex", args, stdin)
	if err != nil {
		return Response{}, err
	}
	ev := parseCodexEvents(res.stdout)
	switch {
	case ev.failure != "":
		return Response{}, errors.New(withStderr(ev.failure, res.stderr))
	case res.exitErr != nil:
		return Response{}, errors.New(withStderr(res.exitErr.Error(), res.stderr))
	case ev.text == "":
		return Response{}, errors.New(withStderr("no reply produced", res.stderr))
	}
	session := ev.thread
	if session == "" {
		session = req.Session
	}
	return Response{Session: session, Text: ev.text}, nil
}

type codexEvents struct {
	thread  string // thread_id from thread.started
	text    string // last agent_message text
	failure string // message from the last error or turn.failed event
}

// parseCodexEvents reads codex's JSONL event stream. Lines that are not
// JSON events are skipped. Items of type "error" are warnings (e.g. missing
// model metadata) and are ignored; top-level "error" and "turn.failed"
// events are failures.
func parseCodexEvents(out []byte) codexEvents {
	var ev codexEvents
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var e struct {
			Type     string `json:"type"`
			ThreadID string `json:"thread_id"`
			Message  string `json:"message"`
			Item     struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"item"`
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		switch e.Type {
		case "thread.started":
			ev.thread = e.ThreadID
		case "item.completed":
			if e.Item.Type == "agent_message" {
				ev.text = e.Item.Text
			}
		case "error":
			ev.failure = orDefault(e.Message, "error event")
		case "turn.failed":
			ev.failure = orDefault(e.Error.Message, ev.failure, "turn failed")
		}
	}
	return ev
}

func orDefault(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}
