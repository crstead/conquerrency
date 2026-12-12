// Package config loads ~/.config/conquerrency/config.toml.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/crstead/conquerrency/internal/check"
	"github.com/crstead/conquerrency/internal/tutor/backend"
)

// Config holds the user's settings. Every field is optional.
type Config struct {
	Tutor struct {
		Backend string `toml:"backend"` // one of Backends
		Model   string `toml:"model"`   // empty: the backend's own default; ollama needs one
	} `toml:"tutor"`
	Check struct {
		CPU     string `toml:"cpu"`
		Count   int    `toml:"count"`
		Timeout string `toml:"timeout"`
	} `toml:"check"`
	Shell struct {
		Mouse *bool `toml:"mouse"` // unset: true
	} `toml:"shell"`
}

// Mouse reports whether the shell captures the mouse, for wheel
// scrolling; on unless shell.mouse is false.
func (c Config) Mouse() bool { return c.Shell.Mouse == nil || *c.Shell.Mouse }

// Example is written as documentation by `conq config` (and in the README).
const Example = `# ~/.config/conquerrency/config.toml

[tutor]
# backend = "codex" # codex | claude | gemini | ollama | none
#                   # unset: the first of codex, claude and gemini on PATH
# model = ""        # empty: the CLI's own default; ollama needs one, e.g. "qwen3"

[check]
# Defaults for the Standard checks; an exercise's own settings win.
# cpu = "1,2,4"
# count = 5
# timeout = "10s"

[shell]
# mouse = true      # the wheel scrolls; hold Shift to select text. false: no capture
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
	if c.Tutor.Backend != "" && !slices.Contains(Backends, c.Tutor.Backend) {
		return c, fmt.Errorf("%s: tutor.backend must be one of %s", path, strings.Join(Backends, ", "))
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

// Backends are the valid values of tutor.backend.
var Backends = append(backend.Names(), "none")

// SetTutorBackend saves backend as tutor.backend in the config at path,
// creating the file if need be. It edits the file as text, so comments
// and other settings survive.
func SetTutorBackend(path, backend string) error {
	if !slices.Contains(Backends, backend) {
		return fmt.Errorf("tutor backend must be one of %s", strings.Join(Backends, ", "))
	}
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	setting := fmt.Sprintf("backend = %q", backend)
	lines := strings.Split(string(b), "\n")
	section, tutorAt, done := "", -1, false
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			section = strings.Trim(t, "[] ")
			if section == "tutor" {
				tutorAt = i
			}
			continue
		}
		if section == "tutor" && backendKey.MatchString(t) {
			lines[i] = setting
			done = true
			break
		}
	}
	text := strings.Join(lines, "\n")
	switch {
	case done:
	case tutorAt >= 0:
		text = strings.Join(slices.Insert(lines, tutorAt+1, setting), "\n")
	default:
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		text += "[tutor]\n" + setting + "\n"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// backendKey matches an uncommented tutor.backend setting.
var backendKey = regexp.MustCompile(`^backend\s*=`)
