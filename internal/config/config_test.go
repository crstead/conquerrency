package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetTutorBackend(t *testing.T) {
	for _, tc := range []struct{ name, before, want string }{
		{"no file", "", "[tutor]\nbackend = \"claude\"\n"},
		{"replace", "[tutor]\n# a comment\nbackend = \"codex\"\nmodel = \"x\"\n", "[tutor]\n# a comment\nbackend = \"claude\"\nmodel = \"x\"\n"},
		{"commented out", "[tutor]\n# backend = \"codex\"\n", "[tutor]\nbackend = \"claude\"\n# backend = \"codex\"\n"},
		{"other section only", "[check]\ncount = 3\n", "[check]\ncount = 3\n[tutor]\nbackend = \"claude\"\n"},
		{"other section's backend", "[check]\nbackend = 1\n[tutor]\n", "[check]\nbackend = 1\n[tutor]\nbackend = \"claude\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sub", "config.toml")
			if tc.before != "" {
				os.MkdirAll(filepath.Dir(path), 0o755)
				os.WriteFile(path, []byte(tc.before), 0o644)
			}
			if err := SetTutorBackend(path, "claude"); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(path)
			if string(got) != tc.want {
				t.Errorf("got\n%q\nwant\n%q", got, tc.want)
			}
		})
	}
	if err := SetTutorBackend(filepath.Join(t.TempDir(), "c.toml"), "gpt"); err == nil {
		t.Error("accepted an unknown backend")
	}
}

func TestMouse(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       bool
	}{
		{"unset", "", true},
		{"on", "[shell]\nmouse = true\n", true},
		{"off", "[shell]\nmouse = false\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			os.WriteFile(path, []byte(tc.text), 0o644)
			c, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.Mouse(); got != tc.want {
				t.Errorf("Mouse() = %v, want %v", got, tc.want)
			}
		})
	}
}

// Every backend's name is accepted, and only those and none.
func TestLoadBackend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	for _, name := range []string{"codex", "claude", "gemini", "ollama", "none"} {
		if err := os.WriteFile(path, []byte("[tutor]\nbackend = \""+name+"\"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if c, err := Load(path); err != nil || c.Tutor.Backend != name {
			t.Errorf("%s: %+v, %v", name, c.Tutor, err)
		}
	}
	if err := os.WriteFile(path, []byte("[tutor]\nbackend = \"cursor\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "codex, claude, gemini, ollama, none") {
		t.Errorf("err = %v, want the names listed", err)
	}
}
