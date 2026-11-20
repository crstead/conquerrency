package editor

import "time"

// Saves continuous typing, but on a fixed ticker from when Autosave
// started, not maxDelay after the first unsaved edit: the saves come at the
// wrong times (sometimes almost at once after an edit).
func Autosave(edits <-chan string, quiet, maxDelay time.Duration, save func(doc string)) {
	tick := time.NewTicker(maxDelay)
	defer tick.Stop()
	var doc string
	dirty := false
	for {
		select {
		case d, ok := <-edits:
			if !ok {
				if dirty {
					save(doc)
				}
				return
			}
			doc, dirty = d, true
		case <-time.After(quiet):
			if dirty {
				save(doc)
				dirty = false
			}
		case <-tick.C:
			if dirty {
				save(doc)
				dirty = false
			}
		}
	}
}
