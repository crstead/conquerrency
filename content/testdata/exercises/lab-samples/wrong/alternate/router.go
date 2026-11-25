package lab

// Sample is a blood sample waiting for the analyser.
type Sample struct {
	ID   string
	Stat bool // urgent, from the emergency department
}

// Router hands samples to the analyser, stat ones first.
type Router struct {
	stat     <-chan Sample
	routine  <-chan Sample
	lastStat bool
}

func NewRouter(stat, routine <-chan Sample) *Router {
	return &Router{stat: stat, routine: routine}
}

// Takes a routine sample after every stat one when both are waiting: the
// routine queue gets as much of the analyser as the emergency department.
func (r *Router) Next() Sample {
	if r.lastStat {
		select {
		case s := <-r.routine:
			r.lastStat = false
			return s
		default:
		}
	}
	select {
	case s := <-r.stat:
		r.lastStat = true
		return s
	default:
	}
	select {
	case s := <-r.stat:
		r.lastStat = true
		return s
	case s := <-r.routine:
		r.lastStat = false
		return s
	}
}
