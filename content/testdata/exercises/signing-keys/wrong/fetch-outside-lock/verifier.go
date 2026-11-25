package keys

import (
	"errors"
	"fmt"
	"sync"
)

var ErrBadToken = errors.New("verify: bad token")

// Keys maps a key ID to the identity provider's signing secret.
type Keys map[string]string

// A Token is a login token: the ID of the key it was signed with and its
// signature.
type Token struct {
	User, KeyID, Sig string
}

// A Verifier checks login tokens against the identity provider's signing
// keys, which it fetches the first time it needs them.
type Verifier struct {
	fetch func() (Keys, error) // asks the identity provider

	// The lock covers the check and the store, but not the fetch, so every
	// caller that finds no keys fetches them at the same time.
	mu     sync.Mutex
	loaded bool
	keys   Keys
}

func New(fetch func() (Keys, error)) *Verifier {
	return &Verifier{fetch: fetch}
}

func (v *Verifier) keySet() (Keys, error) {
	v.mu.Lock()
	if v.loaded {
		keys := v.keys
		v.mu.Unlock()
		return keys, nil
	}
	v.mu.Unlock()
	keys, err := v.fetch()
	if err != nil {
		return nil, err
	}
	v.mu.Lock()
	v.keys, v.loaded = keys, true
	v.mu.Unlock()
	return keys, nil
}

// Verify returns nil if tok was signed by the identity provider, and
// ErrBadToken if it wasn't.
func (v *Verifier) Verify(tok Token) error {
	keys, err := v.keySet()
	if err != nil {
		return fmt.Errorf("verify: fetching keys: %w", err)
	}
	return check(keys, tok)
}

// check stands in for checking the token's signature.
func check(keys Keys, tok Token) error {
	secret, ok := keys[tok.KeyID]
	if !ok || tok.Sig != Sign(secret, tok.User) {
		return ErrBadToken
	}
	return nil
}

// Sign is what the identity provider signs a user's token with.
func Sign(secret, user string) string {
	return secret + "/" + user
}
