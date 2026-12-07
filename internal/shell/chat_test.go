package shell

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var keyCtrlT = tea.KeyPressMsg{Code: 't', Mod: tea.ModCtrl}

func chatTUI(t *testing.T, replies ...string) (*tui, *env) {
	e := withTutor(t, &scripted{replies: replies})
	e.s.SetChatPopup(true)
	u := newTUI(t, e)
	u.send("/next")
	return u, e
}

// Sending a message opens the popup; the reply is read there, and the
// transcript only notes it.
func TestChatPopupOpensOnAMessage(t *testing.T) {
	u, _ := chatTUI(t, "Which goroutine blocks first?")
	u.send("it deadlocks")
	if !u.m.chat {
		t.Fatal("sending a message didn't open the chat")
	}
	sc := u.screen()
	for _, want := range []string{"╭", "Tutor · ", "you", "it deadlocks", "tutor", "Which goroutine blocks first?"} {
		if !strings.Contains(sc, want) {
			t.Errorf("chat popup lacks %q", want)
		}
	}
	if tr := u.transcript(); strings.Contains(tr, "Which goroutine") || strings.Contains(tr, "it deadlocks") || strings.Contains(tr, "tutor replied") {
		t.Errorf("the page behind the chat should be left as it was")
	}
	if !strings.Contains(u.screenLines()[23], "esc close") {
		t.Errorf("no close hint: %q", u.screenLines()[23])
	}
	// The input stays below the popup, for replying.
	if !strings.HasPrefix(u.screenLines()[21], u.m.s.Prompt()) {
		t.Errorf("no input below the popup")
	}
	for _, l := range u.screenLines() {
		if ansi.StringWidth(l) > 80 {
			t.Errorf("line wider than the screen (%d)", ansi.StringWidth(l))
		}
	}

	u.key(keyEsc)
	if u.m.chat {
		t.Fatal("esc didn't close the chat")
	}
	u.key(keyCtrlT)
	if !u.m.chat {
		t.Fatal("ctrl+t didn't open the chat")
	}
	u.key(keyCtrlT)
	if u.m.chat {
		t.Fatal("ctrl+t didn't close the chat")
	}
}

// Slash commands don't open it, and their results show as markers; the
// chat and the Verdict stay readable after the Attempt ends.
func TestChatPopupMarkersAndVerdict(t *testing.T) {
	u, e := chatTUI(t, "ok")
	u.send("/check")
	if u.m.chat {
		t.Error("a command opened the chat")
	}
	u.send("my reasoning")
	u.key(keyEsc)
	e.s.grading = nil
	u.send("/giveup")
	u.key(keyCtrlT)
	sc := u.screen()
	for _, want := range []string{"✗ ", "my reasoning", "Recorded: give up"} {
		if !strings.Contains(sc, want) {
			t.Errorf("chat lacks %q", want)
		}
	}
}

func TestChatPopupWithoutAChat(t *testing.T) {
	u := newTUI(t, withTutor(t, &scripted{}))
	u.key(keyCtrlT)
	if u.m.chat || !strings.Contains(u.transcript(), "No chat yet") {
		t.Error("ctrl+t with no chat should say so")
	}
}

// After a restart the popup shows the saved conversation.
func TestChatPopupAfterResume(t *testing.T) {
	u, e := chatTUI(t, "first reply")
	u.send("my message")
	e.s = e.open()
	e.s.SetChatPopup(true)
	u = newTUI(t, e)
	u.key(keyCtrlT)
	if sc := u.screen(); !strings.Contains(sc, "my message") || !strings.Contains(sc, "first reply") {
		t.Errorf("resumed chat lacks the saved turns")
	}
}

// PgUp scrolls the chat, not the transcript, while it's open.
func TestChatPopupScrolls(t *testing.T) {
	long := strings.Repeat("line\n\n", 40)
	u, _ := chatTUI(t, long+"END")
	u.send("hi")
	if !strings.Contains(u.screen(), "END") {
		t.Fatal("the chat doesn't open at the newest reply")
	}
	off := u.m.vp.YOffset()
	u.key(keyPgUp)
	if strings.Contains(u.screen(), "END") || u.m.vp.YOffset() != off {
		t.Error("pgup didn't scroll the chat alone")
	}
}

// An empty chat says what it's for: on an exercise, your reasoning or a
// question; on a Drill, as before.
func TestEmptyChatSaysWhatItsFor(t *testing.T) {
	u := newTUI(t, withTutor(t, &scripted{}))
	u.send("/next")
	u.key(keyCtrlT)
	if sc := u.screen(); !strings.Contains(sc, "No messages yet. Type below to provide your reasoning or ask a question.") {
		t.Errorf("exercise chat:\n%s", sc)
	}
	e := withTutor(t, &scripted{})
	e.cat = catalogOf(t, "exercises/enqueue-all/", "drills/")
	e.s = e.open()
	u = newTUI(t, e)
	u.send("/drill")
	u.key(keyCtrlT)
	if sc := u.screen(); !strings.Contains(sc, "No messages yet. Type below to ask the Tutor.") {
		t.Errorf("Drill chat:\n%s", sc)
	}
}

// After a give-up a message still opens the chat, for the Attempt just
// ended.
func TestChatPopupAfterTheAttempt(t *testing.T) {
	u, _ := chatTUI(t, "It blocks on the unbuffered send.")
	u.send("/giveup")
	u.send("why did it hang?")
	if !u.m.chat || !strings.Contains(u.screen(), "It blocks on the unbuffered send.") {
		t.Fatal("the message after the give-up didn't go to the chat")
	}
}
