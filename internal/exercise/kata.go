package exercise

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/crstead/conquerrency/internal/check"
)

// katasDir holds the Katas, next to the exercise directories:
//
//	katas/katas.toml       the Kata ids, in the order they're introduced
//	katas/<id>/kata.toml   metadata (see KataMeta)
//	katas/<id>/spec.md     what to write, shown under "What to write" on the
//	                       Kata card, with no headings of its own; the app
//	                       adds "How to finish", so the spec doesn't say it
//	katas/<id>/starter/    stubs copied to the workspace: signatures and doc
//	                       comments, bodies empty (but compiling); no tests
//	katas/<id>/tests/      hidden tests, run by /check with the Standard checks
//	katas/<id>/canonical/  the Canonical version, overlaid on starter/
//	katas/<id>/notes.md    brief notes on why the Canonical version is shaped
//	                       that way and how it usually goes wrong
const katasDir = "katas"

// KataMeta is the content of kata.toml.
type KataMeta struct {
	ID       string         `toml:"id"`
	Title    string         `toml:"title"`
	Concepts []string       `toml:"concepts"` // optional Concept tags
	Check    CheckOverrides `toml:"check"`
}

// Kata is one fully loaded Kata.
type Kata struct {
	KataMeta
	Settings  check.Settings
	Spec      string
	Notes     string
	Starter   check.Files
	Tests     check.Files
	Canonical check.Files
}

// CanonicalFiles returns the starter overlaid with the Canonical version.
func (k *Kata) CanonicalFiles() check.Files {
	return check.Merge(k.Starter, k.Canonical)
}

// Kata returns the Kata with the given id.
func (c *Catalog) Kata(id string) (*Kata, bool) {
	k, ok := c.katas[id]
	return k, ok
}

// KataIDs lists the Kata ids in katas.toml order.
func (c *Catalog) KataIDs() []string {
	ids := make([]string, len(c.Katas))
	for i, k := range c.Katas {
		ids[i] = k.ID
	}
	return ids
}

// loadKatas loads katas/ into c, if there is one. Every Kata directory
// must be listed in katas.toml, and every listed id must have one.
func loadKatas(fsys fs.FS, c *Catalog) []error {
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }
	if _, err := fs.Stat(fsys, katasDir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	data, err := fs.ReadFile(fsys, path.Join(katasDir, "katas.toml"))
	if err != nil {
		return []error{err}
	}
	var list struct {
		Katas []string `toml:"katas"`
	}
	md, err := toml.Decode(string(data), &list)
	if err != nil {
		return []error{fmt.Errorf("katas/katas.toml: %w", err)}
	}
	if und := md.Undecoded(); len(und) > 0 {
		fail("katas/katas.toml: unknown keys %v", und)
	}
	listed := map[string]bool{}
	for _, id := range list.Katas {
		if listed[id] {
			fail("katas/katas.toml: %q is listed twice", id)
		}
		listed[id] = true
	}
	entries, err := fs.ReadDir(fsys, katasDir)
	if err != nil {
		return []error{err}
	}
	for _, d := range entries {
		if d.IsDir() && !listed[d.Name()] {
			fail("katas/%s isn't listed in katas/katas.toml", d.Name())
		}
	}
	for _, id := range list.Katas {
		dir := path.Join(katasDir, id)
		sub, err := fs.Sub(fsys, dir)
		if err == nil {
			_, err = fs.Stat(sub, ".")
		}
		if err != nil {
			fail("katas/katas.toml lists %q, but there's no katas/%s/", id, id)
			continue
		}
		k, err := loadKata(sub, id, c)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", dir, err))
			continue
		}
		c.Katas = append(c.Katas, k)
		c.katas[k.ID] = k
	}
	return errs
}

func loadKata(fsys fs.FS, dir string, c *Catalog) (*Kata, error) {
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	data, err := fs.ReadFile(fsys, "kata.toml")
	if err != nil {
		return nil, err
	}
	k := &Kata{}
	md, err := toml.Decode(string(data), &k.KataMeta)
	if err != nil {
		return nil, fmt.Errorf("kata.toml: %w", err)
	}
	if und := md.Undecoded(); len(und) > 0 {
		fail("kata.toml: unknown keys %v", und)
	}
	if k.ID != dir {
		fail("id %q doesn't match directory name", k.ID)
	}
	if !idPattern.MatchString(k.ID) {
		fail("id %q must be kebab-case", k.ID)
	}
	if _, clash := c.byID[k.ID]; clash {
		fail("id %q is also an exercise id; workspaces need them distinct", k.ID)
	}
	if k.Title == "" {
		fail("missing title")
	}
	for _, id := range k.Concepts {
		if _, ok := c.concepts[id]; !ok {
			fail("concept %q isn't in curriculum.toml", id)
		}
	}
	k.Settings = k.Check.settings(fail)

	text := func(name string) string {
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			fail("missing %s", name)
			return ""
		}
		if strings.TrimSpace(string(b)) == "" {
			fail("%s is empty", name)
		}
		return string(b)
	}
	k.Spec = text("spec.md")
	k.Notes = text("notes.md")
	if strings.HasPrefix(k.Spec, "#") || strings.Contains(k.Spec, "\n#") {
		fail("spec.md: no headings; the app shows it under \"What to write\"")
	}
	for _, phrase := range []string{"/check", "/giveup"} {
		if strings.Contains(k.Spec, phrase) {
			fail("spec.md: %q is added by the app; leave it out", phrase)
		}
	}

	files := func(sub string) check.Files {
		out, err := readTree(fsys, sub)
		if err != nil {
			fail("%s: %v", sub, err)
		}
		if len(out) == 0 {
			fail("missing or empty %s/", sub)
		}
		return out
	}
	k.Starter = files("starter")
	k.Tests = files("tests")
	k.Canonical = files("canonical")
	for name := range k.Starter {
		if strings.HasSuffix(name, "_test.go") {
			fail("starter/%s: Katas have no visible tests", name)
		}
	}
	for name := range k.Canonical {
		if strings.HasSuffix(name, "_test.go") {
			fail("canonical/%s: the Canonical version has no tests", name)
		}
	}
	for name := range k.Tests {
		if !strings.HasSuffix(name, "_test.go") {
			fail("tests/%s: hidden tests must be _test.go files", name)
		}
		if _, clash := k.Starter[name]; clash {
			fail("tests/%s would overwrite a starter file", name)
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return k, nil
}
