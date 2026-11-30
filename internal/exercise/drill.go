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

// drillsDir holds the Drills, next to exercisesDir:
//
//	drills/drills.toml       the Drill ids, in the order they're introduced
//	drills/<id>/drill.toml   metadata (see DrillMeta)
//	drills/<id>/spec.md     what to write, shown under "Your task" on the
//	                       Drill card, with no headings of its own; the app
//	                       adds "How to finish", so the spec doesn't say it
//	drills/<id>/starter/    stubs copied to the workspace: signatures and doc
//	                       comments, bodies empty (but compiling); no tests
//	drills/<id>/tests/      hidden tests, run by /check with the Standard checks
//	drills/<id>/canonical/  the Canonical version, overlaid on starter/
//	drills/<id>/notes.md    brief notes on why the Canonical version is shaped
//	                       that way and how it usually goes wrong
const drillsDir = "drills"

// DrillMeta is the content of drill.toml.
type DrillMeta struct {
	ID       string         `toml:"id"`
	Title    string         `toml:"title"`
	Group    string         `toml:"group"`    // GroupPrimitive or GroupPattern
	Concepts []string       `toml:"concepts"` // optional Concept tags
	Check    CheckOverrides `toml:"check"`
}

// The groups a Drill belongs to, as /map lists them: a primitive is one
// building block (a WaitGroup, a select with a timeout), a pattern combines
// them (a worker pool, fan-in).
const (
	GroupPrimitive = "primitive"
	GroupPattern   = "pattern"
)

// Drill is one fully loaded Drill.
type Drill struct {
	DrillMeta
	Settings  check.Settings
	Spec      string
	Notes     string
	Starter   check.Files
	Tests     check.Files
	Canonical check.Files
}

// CanonicalFiles returns the starter overlaid with the Canonical version.
func (k *Drill) CanonicalFiles() check.Files {
	return check.Merge(k.Starter, k.Canonical)
}

// Drill returns the Drill with the given id.
func (c *Catalog) Drill(id string) (*Drill, bool) {
	k, ok := c.drills[id]
	return k, ok
}

// DrillIDs lists the Drill ids in drills.toml order.
func (c *Catalog) DrillIDs() []string {
	ids := make([]string, len(c.Drills))
	for i, k := range c.Drills {
		ids[i] = k.ID
	}
	return ids
}

// loadDrills loads drills/ into c, if there is one. Every Drill directory
// must be listed in drills.toml, and every listed id must have one.
func loadDrills(fsys fs.FS, c *Catalog) []error {
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }
	if _, err := fs.Stat(fsys, drillsDir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	data, err := fs.ReadFile(fsys, path.Join(drillsDir, "drills.toml"))
	if err != nil {
		return []error{err}
	}
	var list struct {
		Drills []string `toml:"drills"`
	}
	md, err := toml.Decode(string(data), &list)
	if err != nil {
		return []error{fmt.Errorf("drills/drills.toml: %w", err)}
	}
	if und := md.Undecoded(); len(und) > 0 {
		fail("drills/drills.toml: unknown keys %v", und)
	}
	listed := map[string]bool{}
	for _, id := range list.Drills {
		if listed[id] {
			fail("drills/drills.toml: %q is listed twice", id)
		}
		listed[id] = true
	}
	entries, err := fs.ReadDir(fsys, drillsDir)
	if err != nil {
		return []error{err}
	}
	for _, d := range entries {
		if d.IsDir() && !listed[d.Name()] {
			fail("drills/%s isn't listed in drills/drills.toml", d.Name())
		}
	}
	for _, id := range list.Drills {
		dir := path.Join(drillsDir, id)
		sub, err := fs.Sub(fsys, dir)
		if err == nil {
			_, err = fs.Stat(sub, ".")
		}
		if err != nil {
			fail("drills/drills.toml lists %q, but there's no drills/%s/", id, id)
			continue
		}
		k, err := loadDrill(sub, id, c)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", dir, err))
			continue
		}
		c.Drills = append(c.Drills, k)
		c.drills[k.ID] = k
	}
	return errs
}

func loadDrill(fsys fs.FS, dir string, c *Catalog) (*Drill, error) {
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	data, err := fs.ReadFile(fsys, "drill.toml")
	if err != nil {
		return nil, err
	}
	k := &Drill{}
	md, err := toml.Decode(string(data), &k.DrillMeta)
	if err != nil {
		return nil, fmt.Errorf("drill.toml: %w", err)
	}
	if und := md.Undecoded(); len(und) > 0 {
		fail("drill.toml: unknown keys %v", und)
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
	if k.Group != GroupPrimitive && k.Group != GroupPattern {
		fail("group %q must be %q or %q", k.Group, GroupPrimitive, GroupPattern)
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
		fail("spec.md: no headings; the app shows it under \"Your task\"")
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
			fail("starter/%s: Drills have no visible tests", name)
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
