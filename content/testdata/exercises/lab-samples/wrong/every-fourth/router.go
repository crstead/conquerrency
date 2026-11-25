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
	calls   int
}

func NewRouter(stat, routine <-chan Sample) *Router {
	return &Router{stat: stat, routine: routine}
}

// Every fourth call prefers a routine sample, counting calls rather than
// stat samples in a row: right after a routine sample it may let only one
// or two stat ones go first.
func (r *Router) Next() Sample {
	r.calls++
	if r.calls%4 == 0 {
		select {
		case s := <-r.routine:
			return s
		default:
		}
	}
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
