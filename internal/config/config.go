// Package config loads ~/.config/conquerrency/config.toml.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/crstead/conquerrency/internal/check"
)

// Config holds the user's settings. Every field is optional.
type Config struct {
	Tutor struct {
		Backend string `toml:"backend"` // "codex", "claude" or "none"
		Model   string `toml:"model"`   // empty: the CLI's own default
	} `toml:"tutor"`
	Check struct {
		CPU     string `toml:"cpu"`
		Count   int    `toml:"count"`
		Timeout string `toml:"timeout"`
	} `toml:"check"`
}

// Example is written as documentation by `conq config` (and in the README).
const Example = `# ~/.config/conquerrency/config.toml

[tutor]
# backend = "codex" # codex | claude | none; unset: codex, else claude, if on PATH
# model = ""        # empty: the CLI's own default

[check]
# Defaults for the Standard checks; an exercise's own settings win.
# cpu = "1,2,4"
# count = 5
# timeout = "10s"
`

// DefaultPath is config.toml under $XDG_CONFIG_HOME (default ~/.config).
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "conquerrency", "config.toml"), nil
}

// Load reads the config at path; a missing file gives the defaults.
func Load(path string) (Config, error) {
	var c Config
	md, err := toml.DecodeFile(path, &c)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	if und := md.Undecoded(); len(und) > 0 {
		return c, fmt.Errorf("%s: unknown keys %v", path, und)
	}
	switch c.Tutor.Backend {
	case "", "codex", "claude", "none":
	default:
		return c, fmt.Errorf("%s: tutor.backend must be codex, claude or none", path)
	}
	if _, err := c.CheckDefaults(); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// CheckDefaults is the configured check settings, with the package
// defaults for anything unset.
func (c Config) CheckDefaults() (check.Settings, error) {
	s := check.Settings{CPU: c.Check.CPU, Count: c.Check.Count}
	if c.Check.Timeout != "" {
		d, err := time.ParseDuration(c.Check.Timeout)
		if err != nil || d <= 0 {
			return s, fmt.Errorf("check.timeout %q isn't a positive duration", c.Check.Timeout)
		}
		s.Timeout = d
	}
	return s.WithDefaults(), nil
}
