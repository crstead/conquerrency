package shell

import (
	"sort"
	"strings"

	"github.com/crstead/conquerrency/internal/tutor/backend"
)

// argChoices are the slash-menu suggestions for the argument of a command
// (name, with the slash) given what's been typed so far, best match first;
// nil for commands without suggestions. Each suggestion's name is the
// whole command line it runs.
func (s *Session) argChoices(name, query string) []command {
	var all []command
	switch name {
	case "/practice":
		for _, t := range s.catalog.Topics {
			all = append(all, command{name: "/practice " + t.ID, show: t.ID, desc: t.Title + " · Topic", match: t.Title})
			for _, k := range t.Concepts {
				all = append(all, command{name: "/practice " + k.ID, show: "  " + k.ID, desc: k.Title, match: k.Title})
			}
		}
	case "/drill":
		for _, k := range s.catalog.Drills {
			all = append(all, command{name: "/drill " + k.ID, show: k.ID, desc: k.Title, match: k.Title})
		}
	case "/reset":
		all = s.resetChoices()
	case "/tutor":
		descs := map[string]string{"none": "no Tutor: you grade yourself"}
		for _, k := range backend.Kinds {
			descs[k.Name] = k.Desc
		}
		names := s.tutors
		if len(names) == 0 {
			names = append(backend.Names(), "none")
		}
		for _, n := range names {
			desc := descs[n]
			if n == s.tutorName() {
				desc = strings.TrimPrefix(desc+" · current", " · ")
			}
			all = append(all, command{name: "/tutor " + n, show: n, desc: desc})
		}
	default:
		return nil
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return all
	}
	type scored struct {
		c     command
		score int
	}
	var hits []scored
	for _, c := range all {
		id := strings.TrimPrefix(c.name, name+" ")
		best, ok := fuzzy(query, id)
		if sc, ok2 := fuzzy(query, c.match); ok2 && (!ok || sc > best) {
			best, ok = sc, true
		}
		if ok {
			c.show = strings.TrimSpace(c.show) // no tree indent in a ranked list
			hits = append(hits, scored{c, best})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	out := make([]command, len(hits))
	for i, h := range hits {
		out[i] = h.c
	}
	return out
}

// fuzzy reports whether the characters of query appear in s in order,
// ignoring case and spaces in the query, and scores the match: a prefix
// beats a match at the start of a word, which beats a substring, which
// beats letters scattered through s. Shorter targets win ties.
func fuzzy(query, s string) (int, bool) {
	q := strings.ReplaceAll(strings.ToLower(query), " ", "")
	t := strings.ToLower(s)
	if q == "" || t == "" {
		return 0, q == ""
	}
	switch {
	case strings.HasPrefix(t, q):
		return 4000 - len(t), true
	case atWordStart(t, q):
		return 3000 - len(t), true
	case strings.Contains(t, q):
		return 2000 - len(t), true
	}
	score, from := 0, 0
	for i := 0; i < len(q); i++ {
		j := strings.IndexByte(t[from:], q[i])
		if j < 0 {
			return 0, false
		}
		j += from
		if j == from && i > 0 {
			score += 5 // runs of consecutive letters
		}
		if wordStart(t, j) {
			score += 10
		}
		from = j + 1
	}
	return 1000 + score - len(t), true
}

// atWordStart reports whether q occurs in t starting at a word.
func atWordStart(t, q string) bool {
	for i := 1; i < len(t); i++ {
		if wordStart(t, i) && strings.HasPrefix(t[i:], q) {
			return true
		}
	}
	return false
}

func wordStart(t string, i int) bool {
	return i == 0 || strings.ContainsRune(" -_/.", rune(t[i-1]))
}
