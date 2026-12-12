package backend

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// transcript is a conversation kept by conq itself, for a backend that
// can't continue one: every turn sends the whole of it.
type transcript struct {
	ID       string    `json:"-"`
	System   string    `json:"system"`
	Messages []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"` // "user" or "assistant"
	Content string `json:"content"`
}

// transcriptDir is where transcripts are kept, under the working directory.
const transcriptDir = "conversations"

var transcriptID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// openTranscript loads the conversation req continues, or starts one with
// req.System when req.Session is empty.
func openTranscript(o Options, req Request) (transcript, error) {
	if req.Session == "" {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			return transcript{}, err
		}
		return transcript{ID: hex.EncodeToString(b), System: req.System}, nil
	}
	if !transcriptID.MatchString(req.Session) {
		return transcript{}, fmt.Errorf("unknown conversation %q", req.Session)
	}
	b, err := os.ReadFile(filepath.Join(o.Dir, transcriptDir, req.Session+".json"))
	if err != nil {
		return transcript{}, fmt.Errorf("can't continue the conversation: %w", err)
	}
	t := transcript{ID: req.Session}
	if err := json.Unmarshal(b, &t); err != nil {
		return transcript{}, fmt.Errorf("can't continue the conversation: %w", err)
	}
	return t, nil
}

// save writes t under o.Dir.
func (t transcript) save(o Options) error {
	dir := filepath.Join(o.Dir, transcriptDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, t.ID+".json.tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, t.ID+".json"))
}

// flatten is the whole conversation as one prompt, for a CLI that takes a
// single message: the instructions, the earlier turns, then the last
// message, which is the one to answer.
func (t transcript) flatten() string {
	var b strings.Builder
	if t.System != "" {
		b.WriteString(t.System + "\n\n")
	}
	last := len(t.Messages) - 1
	if last > 0 {
		b.WriteString("<conversation_so_far>\n")
		for _, m := range t.Messages[:last] {
			fmt.Fprintf(&b, "<%s>\n%s\n</%s>\n", m.Role, m.Content, m.Role)
		}
		b.WriteString("</conversation_so_far>\n\nReply to this message:\n\n")
	}
	if last >= 0 {
		b.WriteString(t.Messages[last].Content)
	}
	return b.String()
}

// withSchema adds, for a backend that can't enforce a JSON Schema, an
// instruction to reply in JSON matching it.
func withSchema(prompt string, schema []byte) (string, error) {
	if len(schema) == 0 {
		return prompt, nil
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, schema); err != nil {
		return "", fmt.Errorf("invalid schema: %w", err)
	}
	return prompt + "\n\nReply with only a JSON object matching this JSON Schema, with no other text and no code fence:\n" + buf.String(), nil
}

// jsonReply is the JSON object in a reply, compacted: the reply may wrap
// it in a code fence or a sentence despite being asked not to.
func jsonReply(text string) (string, error) {
	start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if start < 0 || end < start {
		return "", errors.New("the reply holds no JSON object")
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(text[start:end+1])); err != nil {
		return "", fmt.Errorf("the reply's JSON is invalid: %w", err)
	}
	return buf.String(), nil
}
