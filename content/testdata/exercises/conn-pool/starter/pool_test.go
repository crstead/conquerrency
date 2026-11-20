package pool

import "testing"

func TestReuse(t *testing.T) {
	dials := 0
	p := New(2, func() (*Conn, error) {
		dials++
		return &Conn{ID: dials}, nil
	})
	a, err := p.Get()
	if err != nil {
		t.Fatal(err)
	}
	p.Put(a)
	b, err := p.Get()
	if err != nil {
		t.Fatal(err)
	}
	if a != b || dials != 1 {
		t.Errorf("Get after Put dialled again (%d dials), want the idle connection reused", dials)
	}
	if open, idle := p.Stats(); open != 1 || idle != 0 {
		t.Errorf("Stats = %d open, %d idle; want 1, 0", open, idle)
	}
}
