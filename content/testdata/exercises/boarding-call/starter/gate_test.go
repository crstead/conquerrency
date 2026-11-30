package gate

import (
	"slices"
	"testing"
)

func TestBoardAfterOpen(t *testing.T) {
	g := NewGate()
	done := make(chan struct{})
	go func() {
		g.Board("Okafor")
		close(done)
	}()
	g.Open()
	<-done
	g.Board("Lindqvist")
	if got, want := g.Boarded(), []string{"Okafor", "Lindqvist"}; !slices.Equal(got, want) {
		t.Errorf("Boarded() = %v, want %v", got, want)
	}
}
