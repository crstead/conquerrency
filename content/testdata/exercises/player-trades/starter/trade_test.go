package game

import (
	"errors"
	"testing"
)

var prices = map[string]int{"sword": 100, "shield": 80, "potion": 10}

func TestSwap(t *testing.T) {
	d := &Desk{Value: func(item string) int { return prices[item] }}
	alice := NewPlayer(1, "sword")
	bob := NewPlayer(2, "shield", "potion")

	if err := d.Swap(alice, "sword", bob, "shield"); err != nil {
		t.Fatalf("sword for shield: %v", err)
	}
	if alice.Count("shield") != 1 || bob.Count("sword") != 1 || alice.Count("sword") != 0 {
		t.Errorf("after the trade alice has %d shield, %d sword; bob has %d sword",
			alice.Count("shield"), alice.Count("sword"), bob.Count("sword"))
	}
	if err := d.Swap(alice, "shield", bob, "potion"); !errors.Is(err, ErrUnfair) {
		t.Errorf("shield for potion: got %v, want ErrUnfair", err)
	}
}
