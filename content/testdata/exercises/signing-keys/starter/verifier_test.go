package keys

import (
	"errors"
	"testing"
)

func TestRecoversFromOutage(t *testing.T) {
	down := errors.New("identity provider: 503")
	calls := 0
	v := New(func() (Keys, error) {
		calls++
		if calls == 1 {
			return nil, down // a brief outage at startup
		}
		return Keys{"k1": "s3cret"}, nil
	})
	tok := Token{User: "ana", KeyID: "k1", Sig: Sign("s3cret", "ana")}
	if err := v.Verify(tok); !errors.Is(err, down) {
		t.Fatalf("Verify during the outage = %v, want the fetch error", err)
	}
	if err := v.Verify(tok); err != nil {
		t.Errorf("Verify after the outage = %v, want nil", err)
	}
}
