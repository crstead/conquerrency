package lab

import "testing"

func TestStatGoesFirst(t *testing.T) {
	stat := make(chan Sample, 1)
	routine := make(chan Sample, 1)
	routine <- Sample{ID: "ward-1"}
	stat <- Sample{ID: "ed-1", Stat: true}
	r := NewRouter(stat, routine)
	if s := r.Next(); s.ID != "ed-1" {
		t.Fatalf("first sample is %s, want the stat one, ed-1", s.ID)
	}
	if s := r.Next(); s.ID != "ward-1" {
		t.Fatalf("second sample is %s, want ward-1", s.ID)
	}
}
