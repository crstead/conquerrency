package shell

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

const goSnippet = "func worker(jobs <-chan int) {\n\tfor j := range jobs {\n\t\tgo handle(j)\n\t}\n}\n\nfunc main() {\n\tmain2()\n}\n"

func TestLooksLikeCode(t *testing.T) {
	for _, c := range []struct {
		name string
		text string
		want bool
	}{
		{"go", goSnippet, true},
		{"package", "package main\n\nimport \"fmt\"\n", true},
		{"prose", "I think the bug is that\nthe workers never stop,\nso the program hangs\nat the end.\nWhat do you think?\nThanks", false},
		{"one line", "x := 1", false},
		{"mostly prose", "I changed this:\nx := 1\nand then it worked, but\nI don't know why\nit did\nor why not\nbefore\nreally", false},
		{"blank", "\n\n", false},
	} {
		if got := looksLikeCode(c.text); got != c.want {
			t.Errorf("%s: looksLikeCode = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestExpandPastes(t *testing.T) {
	code := paste{chip: pasteChip(1, 9), text: goSnippet}
	prose := paste{chip: pasteChip(2, 6), text: "a\nb\nc\nd\ne\nf\n"}
	for _, c := range []struct {
		name, in, want string
	}{
		{"fenced", "look: " + code.chip + " why?", "look: \n```go\n" + strings.TrimRight(goSnippet, "\n") + "\n```\n why?"},
		{"own line", code.chip, "```go\n" + strings.TrimRight(goSnippet, "\n") + "\n```"},
		{"already fenced", "```\n" + code.chip + "\n```", "```\n" + strings.TrimRight(goSnippet, "\n") + "\n```"},
		{"prose", "x " + prose.chip, "x a\nb\nc\nd\ne\nf"},
		{"deleted", "just this", "just this"},
	} {
		if got := expandPastes(c.in, []paste{code, prose}); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	if got := expandPastes(pasteChip(1, 6), []paste{{pasteChip(1, 6), "```go\nx := 1\ny := 2\n```\na\nb"}}); strings.Count(got, "```") != 2 {
		t.Errorf("a paste with its own fences was fenced again: %q", got)
	}
	if pasteChip(1, 3) == pasteChip(2, 3) {
		t.Error("chips aren't unique")
	}
}

func TestLearnerTextShowsCode(t *testing.T) {
	var f textFormat
	f.width.Store(60)
	got := f.learnerText("see:\n```go\nfunc f() {\n\treturn\n}\n```\nok?")
	for _, want := range []string{"see:", "    func f() {", "        return", "ok?"} {
		if !strings.Contains(got, want) {
			t.Errorf("learner text lacks %q: %q", want, got)
		}
	}
	if strings.Contains(got, "```") || strings.Contains(got, "\t") {
		t.Errorf("fences or tabs left in: %q", got)
	}
}

// A long paste shows as a chip in the input and the transcript; the
// Tutor gets it in full, fenced, tabs and all.
func TestLongPasteCollapses(t *testing.T) {
	u, e := chatTUI(t, "ok")
	u.update(tea.PasteMsg{Content: goSnippet})
	chip := pasteChip(1, 9)
	if v := u.m.input.Value(); v != chip {
		t.Fatalf("input = %q, want the chip", v)
	}
	u.m.input.InsertString(" why does it hang?")
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	b := e.b
	last := b.prompts[len(b.prompts)-1]
	if !strings.Contains(last, "```go\n"+strings.TrimRight(goSnippet, "\n")+"\n```\n why does it hang?") {
		t.Errorf("the Tutor didn't get the paste in full")
	}
	if tr := u.transcript(); !strings.Contains(tr, chip+" why does it hang?") || strings.Contains(tr, "go handle(j)") {
		t.Errorf("the transcript should echo the chip, not the paste")
	}
	if sc := u.screen(); !strings.Contains(sc, "        go handle(j)") || strings.Contains(sc, "```") {
		t.Errorf("the chat doesn't show the paste as code")
	}
	if len(u.m.pastes) != 0 {
		t.Error("pastes kept after sending")
	}
}

func TestShortPasteGoesIn(t *testing.T) {
	u, _ := chatTUI(t)
	u.update(tea.PasteMsg{Content: "a\r\n\tb\r\n"})
	if v := u.m.input.Value(); v != "a\n    b\n" {
		t.Errorf("input = %q", v)
	}
	if len(u.m.pastes) != 0 {
		t.Error("a short paste was held back")
	}
}

func TestCtrlCDropsPastes(t *testing.T) {
	u, _ := chatTUI(t)
	u.update(tea.PasteMsg{Content: goSnippet})
	u.key(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if u.m.input.Value() != "" || len(u.m.pastes) != 0 {
		t.Error("ctrl+c didn't clear the input and its pastes")
	}
}

// Ctrl+G opens the editor on the input, pastes expanded; what's saved
// comes back into the input.
func TestCtrlGOpensTheEditor(t *testing.T) {
	u, _ := chatTUI(t)
	u.update(tea.PasteMsg{Content: goSnippet})
	var opened string
	u.m.openEditor = func(text string) tea.Cmd { opened = text; return nil }
	u.key(tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl})
	if !strings.HasPrefix(opened, "```go\nfunc worker") {
		t.Errorf("the editor didn't get the expanded input")
	}
	u.update(editorMsg{text: "edited\n"})
	if u.m.input.Value() != "edited" || len(u.m.pastes) != 0 {
		t.Errorf("input = %q after the editor", u.m.input.Value())
	}
	u.key(keyCtrlT)
	opened = ""
	u.key(tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl})
	if opened != "edited" {
		t.Error("ctrl+g didn't open the editor with the chat open")
	}
}

// The input may grow taller while the chat is open, and the popup keeps
// some room.
func TestInputTallerWithTheChat(t *testing.T) {
	u, _ := chatTUI(t)
	u.update(tea.WindowSizeMsg{Width: 80, Height: 60})
	if u.m.input.MaxHeight != 12 {
		t.Errorf("max height %d without the chat", u.m.input.MaxHeight)
	}
	u.key(keyCtrlT)
	if u.m.input.MaxHeight != 20 {
		t.Errorf("max height %d with the chat, want 20", u.m.input.MaxHeight)
	}
	u.m.input.SetValue(strings.Repeat("line\n", 40))
	u.update(tea.WindowSizeMsg{Width: 80, Height: 60})
	if h := u.m.input.Height(); h != 20 {
		t.Errorf("input height %d, want 20", h)
	}
	if u.m.cv.Height() < 3 {
		t.Errorf("chat left %d lines", u.m.cv.Height())
	}
	if n := len(u.screenLines()); n != 60 {
		t.Errorf("screen has %d lines, want 60", n)
	}
	u.update(tea.WindowSizeMsg{Width: 80, Height: 20})
	if u.m.cv.Height() < 3 {
		t.Errorf("small screen: chat left %d lines", u.m.cv.Height())
	}
	u.key(keyCtrlT)
	if u.m.input.MaxHeight != 12 {
		t.Errorf("max height %d after closing the chat", u.m.input.MaxHeight)
	}
}
