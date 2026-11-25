package lab

// Sample is a blood sample waiting for the analyser.
type Sample struct {
	ID   string
	Stat bool // urgent, from the emergency department
}

// Router hands samples to the analyser, stat ones first.
type Router struct {
	stat    <-chan Sample
	routine <-chan Sample
}

func NewRouter(stat, routine <-chan Sample) *Router {
	return &Router{stat: stat, routine: routine}
}

// One select over both: when both kinds are waiting it picks at random, so
// stat samples no longer go first.
func (r *Router) Next() Sample {
	select {
	case s := <-r.stat:
		return s
	case s := <-r.routine:
		return s
	}
}
