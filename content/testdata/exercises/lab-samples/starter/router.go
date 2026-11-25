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

// Next returns the next sample for the analyser to run, waiting for one if
// none has arrived. Only the analyser's goroutine calls it.
func (r *Router) Next() Sample {
	select {
	case s := <-r.stat:
		return s
	default:
	}
	select {
	case s := <-r.stat:
		return s
	case s := <-r.routine:
		return s
	}
}
