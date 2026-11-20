package editor

import "time"

// One max timer, made once, but reset on every edit like the quiet one: it
// measures from the last edit, not the first unsaved one, so it never fires
// while someone keeps typing.
func Autosave(edits <-chan string, quiet, maxDelay time.Duration, save func(doc string)) {
	quietT := time.NewTimer(quiet)
	maxT := time.NewTimer(maxDelay)
	quietT.Stop()
	maxT.Stop()
	var doc string
	dirty := false
	flush := func() {
		save(doc)
		dirty = false
		quietT.Stop()
		maxT.Stop()
	}
	for {
		var quietC, maxC <-chan time.Time
		if dirty {
			quietC, maxC = quietT.C, maxT.C
		}
		select {
		case d, ok := <-edits:
			if !ok {
				if dirty {
					flush()
				}
				return
			}
			doc, dirty = d, true
			quietT.Reset(quiet)
			maxT.Reset(maxDelay)
		case <-quietC:
			flush()
		case <-maxC:
			flush()
		}
	}
}
