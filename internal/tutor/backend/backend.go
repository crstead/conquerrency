// Package backend runs one Tutor turn through a locally installed agent
// CLI (codex, claude or gemini) or a local Ollama server. Every call runs
// non-interactively, with no tools or read-only, in an empty directory:
// all context arrives in the prompt.
package backend

import "context"

// Backend sends one turn of a conversation to an agent CLI.
type Backend interface {
	// Name is the config name, as in Kinds.
	Name() string
	// Turn sends req.Prompt. With an empty req.Session it starts a new
	// conversation using req.System as the instructions; otherwise it
	// continues that conversation. With req.Schema set, the reply text is
	// JSON matching it.
	Turn(ctx context.Context, req Request) (Response, error)
}

// Request is one turn.
type Request struct {
	Session string // "" starts a new conversation
	System  string // instructions for a new conversation
	Prompt  string
	Schema  []byte // optional JSON Schema for the reply
}

// Response is the agent's reply.
type Response struct {
	Session string // id to continue the conversation
	Text    string // the reply; JSON when the request had a Schema
}
