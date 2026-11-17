package schedule

import "github.com/crstead/conquerrency/internal/exercise"

// FromCatalog builds the Curriculum from the loaded exercises.
func FromCatalog(c *exercise.Catalog) Curriculum {
	var cur Curriculum
	for _, k := range c.Concepts {
		ce := ConceptExercises{ID: k.ID}
		for _, e := range c.ForConcept(k.ID) {
			ce.Exercises = append(ce.Exercises, Exercise{ID: e.ID, Difficulty: e.Difficulty})
		}
		cur = append(cur, ce)
	}
	return cur
}
