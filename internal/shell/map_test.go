package shell

import "testing"

func TestMap(t *testing.T) {
	e := newEnv(t)
	e.must("/map", "1 · PRIMITIVES", "0 of 6 started", "▶ Buffered vs unbuffered blocking", "next new Concept",
		"after Buffered vs", "2 · PATTERNS", "coming later")
	e.do("/practice channels")
	e.do("/giveup")
	e.must("/map", "1 of 6 started", "● Buffered vs unbuffered blocking", "●○○○○", "review tomorrow")
}
