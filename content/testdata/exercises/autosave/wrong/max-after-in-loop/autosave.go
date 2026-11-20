package editor

import "time"

// Adds a maxDelay case the same way as the quiet one, but time.After in the
// select makes a fresh maxDelay on every pass, so every edit pushes it back
// and continuous typing is still never saved.
func Autosave(edits <-chan string, quiet, maxDelay time.Duration, save func(doc string)) {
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
		case <-time.After(maxDelay):
			if dirty {
				save(doc)
				dirty = false
			}
		}
	}
}
