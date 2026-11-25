package lab

// Sample is a blood sample waiting for the analyser.
type Sample struct {
	ID   string
	Stat bool // urgent, from the emergency department
}

// maxStatRun is how many stat samples may run in a row while routine ones
// are waiting.
const maxStatRun = 3

// Router hands samples to the analyser, stat ones first.
type Router struct {
	stat    <-chan Sample
	routine <-chan Sample
	// statRun counts the stat samples run since the last routine one. Only
	// the analyser's goroutine calls Next, so it needs no lock.
	statRun int
}

func NewRouter(stat, routine <-chan Sample) *Router {
	return &Router{stat: stat, routine: routine}
}

// Next returns the next sample for the analyser to run, waiting for one if
// none has arrived. Only the analyser's goroutine calls it.
//
// Strict priority (always take a stat sample when one is ready) means that
// while stat samples keep coming, a routine one is never taken. So after
// maxStatRun stat samples in a row, a waiting routine sample goes first.
func (r *Router) Next() Sample {
	if r.statRun >= maxStatRun {
		select {
		case s := <-r.routine:
			return r.took(s, false)
		default:
		}
	}
	select {
	case s := <-r.stat:
		return r.took(s, true)
	default:
	}
	select {
	case s := <-r.stat:
		return r.took(s, true)
	case s := <-r.routine:
		return r.took(s, false)
	}
}

func (r *Router) took(s Sample, stat bool) Sample {
	if stat {
		r.statRun++
	} else {
		r.statRun = 0
	}
	return s
}
