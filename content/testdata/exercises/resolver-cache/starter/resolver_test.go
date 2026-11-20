package dns

import "testing"

func TestResolveCaches(t *testing.T) {
	asked := 0
	r := NewResolver(func(host string) (string, error) {
		asked++
		return "93.184.215.14", nil
	})
	for range 3 {
		addr, err := r.Resolve("example.com")
		if err != nil || addr != "93.184.215.14" {
			t.Fatalf("Resolve = %q, %v; want 93.184.215.14", addr, err)
		}
	}
	if asked != 1 {
		t.Errorf("upstream asked %d times, want 1", asked)
	}
}
