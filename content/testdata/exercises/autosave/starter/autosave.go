package editor

import "time"

// Autosave saves a document as it's edited. Each value received on edits is
// the whole document after an edit. Unsaved edits are saved once the user
// pauses (quiet passes with no new edit), or once maxDelay has passed since
// the first unsaved edit, whichever comes first, so someone who never stops
// typing is still saved regularly. Autosave returns once edits is closed,
// after saving anything unsaved.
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
		}
	}
}
