package exercise

import (
	"strings"
	"testing"
	"testing/fstest"
)

func withDrills() fstest.MapFS {
	fsys := validConstruction()
	add := func(name, data string) { fsys[name] = &fstest.MapFile{Data: []byte(data)} }
	add("drills/drills.toml", "# In order.\ndrills = [\"second\", \"first\"]\n")
	for id, group := range map[string]string{"first": "pattern", "second": "primitive"} {
		add("drills/"+id+"/drill.toml", "id = \""+id+"\"\ntitle = \"T\"\ngroup = \""+group+"\"\nconcepts = [\"blocking\"]\n[check]\ncount = 2\n")
		add("drills/"+id+"/spec.md", "Write it.\n")
		add("drills/"+id+"/notes.md", "Why.\n")
		add("drills/"+id+"/starter/k.go", "package k\n")
		add("drills/"+id+"/tests/k_test.go", "package k\n")
		add("drills/"+id+"/canonical/k.go", "package k // done\n")
	}
	return fsys
}

func TestLoadDrills(t *testing.T) {
	c, err := Load(withDrills())
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(c.DrillIDs(), ","); got != "second,first" {
		t.Fatalf("Drill order = %s, want drills.toml order", got)
	}
	k, ok := c.Drill("first")
	if !ok {
		t.Fatal("Drill not found")
	}
	if k.Settings.Count != 2 || k.Settings.CPU != "1,2,4" || k.Concepts[0] != "blocking" || k.Group != GroupPattern {
		t.Errorf("unexpected Drill: %+v", k)
	}
	if string(k.CanonicalFiles()["k.go"]) != "package k // done\n" {
		t.Errorf("canonical files = %v", k.CanonicalFiles())
	}
	if len(c.Exercises) != 1 {
		t.Errorf("drills/ was loaded as an exercise: %d exercises", len(c.Exercises))
	}
}

func TestLoadWithoutDrills(t *testing.T) {
	c, err := Load(validConstruction())
	if err != nil || len(c.Drills) != 0 {
		t.Fatalf("drills = %v, err %v", c.Drills, err)
	}
}

func TestDrillValidation(t *testing.T) {
	for _, tt := range []struct {
		name    string
		change  func(fstest.MapFS)
		wantErr string
	}{
		{"unknown concept", func(f fstest.MapFS) {
			f["drills/first/drill.toml"] = &fstest.MapFile{Data: []byte("id = \"first\"\ntitle = \"T\"\nconcepts = [\"nope\"]\n")}
		}, `concept "nope" isn't in curriculum.toml`},
		{"unknown key", func(f fstest.MapFS) {
			f["drills/first/drill.toml"] = &fstest.MapFile{Data: []byte("id = \"first\"\ntitle = \"T\"\nconcept = \"blocking\"\n")}
		}, "unknown keys"},
		{"no group", func(f fstest.MapFS) {
			f["drills/first/drill.toml"] = &fstest.MapFile{Data: []byte("id = \"first\"\ntitle = \"T\"\n")}
		}, `group "" must be "primitive" or "pattern"`},
		{"unknown group", func(f fstest.MapFS) {
			f["drills/first/drill.toml"] = &fstest.MapFile{Data: []byte("id = \"first\"\ntitle = \"T\"\ngroup = \"patterns\"\n")}
		}, `group "patterns" must be`},
		{"wrong id", func(f fstest.MapFS) {
			f["drills/first/drill.toml"] = &fstest.MapFile{Data: []byte("id = \"other\"\ntitle = \"T\"\n")}
		}, "doesn't match directory"},
		{"visible test", func(f fstest.MapFS) {
			f["drills/first/starter/k_test.go"] = &fstest.MapFile{Data: []byte("package k\n")}
		}, "no visible tests"},
		{"test in canonical", func(f fstest.MapFS) {
			f["drills/first/canonical/k_test.go"] = &fstest.MapFile{Data: []byte("package k\n")}
		}, "has no tests"},
		{"hidden non-test", func(f fstest.MapFS) {
			f["drills/first/tests/helper.go"] = &fstest.MapFile{Data: []byte("package k\n")}
		}, "must be _test.go"},
		{"no canonical", func(f fstest.MapFS) { delete(f, "drills/first/canonical/k.go") }, "missing or empty canonical/"},
		{"no tests", func(f fstest.MapFS) { delete(f, "drills/first/tests/k_test.go") }, "missing or empty tests/"},
		{"empty notes", func(f fstest.MapFS) { f["drills/first/notes.md"] = &fstest.MapFile{Data: []byte("\n")} }, "notes.md is empty"},
		{"heading in spec", func(f fstest.MapFS) {
			f["drills/first/spec.md"] = &fstest.MapFile{Data: []byte("## Spec\nWrite it.\n")}
		}, "no headings"},
		{"boilerplate in spec", func(f fstest.MapFS) {
			f["drills/first/spec.md"] = &fstest.MapFile{Data: []byte("Write it, then /check.\n")}
		}, "added by the app"},
		{"unlisted", func(f fstest.MapFS) {
			f["drills/drills.toml"] = &fstest.MapFile{Data: []byte("drills = [\"first\"]\n")}
		}, "drills/second isn't listed"},
		{"listed twice", func(f fstest.MapFS) {
			f["drills/drills.toml"] = &fstest.MapFile{Data: []byte("drills = [\"first\", \"second\", \"first\"]\n")}
		}, "listed twice"},
		{"listed without directory", func(f fstest.MapFS) {
			f["drills/drills.toml"] = &fstest.MapFile{Data: []byte("drills = [\"first\", \"second\", \"third\"]\n")}
		}, "no drills/third/"},
		{"clashes with an exercise", func(f fstest.MapFS) {
			f["drills/drills.toml"] = &fstest.MapFile{Data: []byte("drills = [\"first\", \"second\", \"ex-one\"]\n")}
			for _, n := range []string{"drill.toml", "spec.md", "notes.md", "starter/k.go", "tests/k_test.go", "canonical/k.go"} {
				data := f["drills/first/"+n].Data
				if n == "drill.toml" {
					data = []byte("id = \"ex-one\"\ntitle = \"T\"\n")
				}
				f["drills/ex-one/"+n] = &fstest.MapFile{Data: data}
			}
		}, "also an exercise id"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fsys := withDrills()
			tt.change(fsys)
			_, err := Load(fsys)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want %q", err, tt.wantErr)
			}
		})
	}
}
