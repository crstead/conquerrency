package stock

import (
	"errors"
	"testing"
)

func TestMoves(t *testing.T) {
	s := New(map[string]int64{"leeds": 10, "bristol": 4})
	if err := s.Move("leeds", "bristol", 6); err != nil {
		t.Fatalf("Move 6 from leeds = %v", err)
	}
	if err := s.Move("leeds", "bristol", 5); !errors.Is(err, ErrShort) {
		t.Errorf("Move 5 from leeds with 4 left = %v, want ErrShort", err)
	}
	if err := s.Move("leeds", "glasgow", 1); !errors.Is(err, ErrUnknown) {
		t.Errorf("Move to glasgow = %v, want ErrUnknown", err)
	}
	r := s.Report()
	if r["leeds"] != 4 || r["bristol"] != 10 || len(r) != 2 {
		t.Errorf("Report = %v, want leeds 4 and bristol 10", r)
	}
}
