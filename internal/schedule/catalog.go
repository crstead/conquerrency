package schedule

import "github.com/crstead/conquerrency/internal/exercise"

// FromCatalog builds the Curriculum from the loaded exercises.
func FromCatalog(c *exercise.Catalog) Curriculum {
	var cur Curriculum
	for _, k := range c.Concepts {
		ce := ConceptExercises{ID: k.ID, Requires: k.Requires}
		for _, e := range c.ForConcept(k.ID) {
			ce.Exercises = append(ce.Exercises, Exercise{ID: e.ID, Difficulty: e.Difficulty})
		}
		cur = append(cur, ce)
	}
	return cur
}

// DrillsFromCatalog lists the Drills in drills.toml order.
func DrillsFromCatalog(c *exercise.Catalog) []Drill {
	out := make([]Drill, len(c.Drills))
	for i, k := range c.Drills {
		out[i] = Drill{ID: k.ID, Concepts: k.Concepts}
	}
	return out
}
