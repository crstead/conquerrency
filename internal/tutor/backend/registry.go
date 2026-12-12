package backend

import "os"

// Kind is one backend conq can use.
type Kind struct {
	Name string // the config name, as in tutor.backend
	Desc string // what it is, for /tutor's menu
	// Auto: picked when tutor.backend is unset and it's available. Ollama
	// isn't, as it needs a model named in tutor.model.
	Auto       bool
	NeedsModel bool
	New        func(Options) Backend
	available  func() bool
}

// Kinds are the backends, in the order an unset tutor.backend tries them.
var Kinds = []Kind{
	{Name: "codex", Desc: "Codex CLI", Auto: true, New: NewCodex},
	{Name: "claude", Desc: "Claude Code", Auto: true, New: NewClaude},
	{Name: "gemini", Desc: "Gemini CLI", Auto: true, New: NewGemini},
	{Name: "ollama", Desc: "a local model through Ollama", NeedsModel: true, New: NewOllama,
		available: func() bool { return onPath("ollama") || os.Getenv("OLLAMA_HOST") != "" }},
}

// Lookup finds the backend named name.
func Lookup(name string) (Kind, bool) {
	for _, k := range Kinds {
		if k.Name == name {
			return k, true
		}
	}
	return Kind{}, false
}

// Names are the backends' config names, in order.
func Names() []string {
	var out []string
	for _, k := range Kinds {
		out = append(out, k.Name)
	}
	return out
}

// Available reports whether k can run here: its CLI is on PATH, or for
// Ollama, the ollama command is, or OLLAMA_HOST is set.
func (k Kind) Available() bool {
	if k.available != nil {
		return k.available()
	}
	return onPath(k.Name)
}

// Available reports whether the backend named name can run here.
func Available(name string) bool {
	k, ok := Lookup(name)
	return ok && k.Available()
}
