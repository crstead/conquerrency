package schedule

import (
	"testing"

	"github.com/crstead/conquerrency/exercises"
	"github.com/crstead/conquerrency/internal/exercise"
)

func TestFirstPickFromRealCatalog(t *testing.T) {
	cat, err := exercise.Load(exercises.FS)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := Next(FromCatalog(cat), nil, day0)
	// enqueue-all is the Difficulty 1 exercise of the first Concept.
	if !ok || got.Exercise != "enqueue-all" || got.Concept != "buffered-vs-unbuffered" {
		t.Fatalf("got %+v, want enqueue-all", got)
	}
}
