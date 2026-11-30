// Package hotconfig holds a config that is read without locks and replaced
// at run time.
package hotconfig

// Config is the configuration. Once stored in a Holder it is never
// modified.
type Config struct {
	Name  string
	Limit int
}

// Holder holds the current Config. It is safe for concurrent use.
type Holder struct {
}

// New returns a Holder holding c.
func New(c Config) *Holder {
	return &Holder{}
}

// Load returns the current Config, without blocking. The caller must not
// modify it.
func (h *Holder) Load() *Config {
	return nil
}

// Store replaces the current Config with c.
func (h *Holder) Store(c Config) {
}

// Update replaces the current Config with f applied to a copy of it,
// without losing concurrent changes: f may be called more than once.
func (h *Holder) Update(f func(Config) Config) {
}
