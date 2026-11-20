package editor

import "time"

// Autosave saves a document as it's edited. Each value received on edits is
// the whole document after an edit. Unsaved edits are saved once the user
// pauses (quiet passes with no new edit), or once maxDelay has passed since
// the first unsaved edit, whichever comes first, so someone who never stops
// typing is still saved regularly. Autosave returns once edits is closed,
// after saving anything unsaved.
func Autosave(edits <-chan string, quiet, maxDelay time.Duration, save func(doc string)) {
	// Two timers, made once. The quiet timer restarts on every edit; the
	// max timer starts on the first unsaved edit and is left alone after
	// that, so continuous typing can't push it back.
	quietT := time.NewTimer(quiet)
	maxT := time.NewTimer(maxDelay)
	quietT.Stop()
	maxT.Stop()
	defer quietT.Stop()
	defer maxT.Stop()

	var doc string
	dirty := false
	flush := func() {
		save(doc)
		dirty = false
		quietT.Stop()
		maxT.Stop()
	}
	for {
		// With nothing unsaved, both timer cases are off: a nil channel
		// is never ready.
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
			if !dirty {
				maxT.Reset(maxDelay)
			}
			doc, dirty = d, true
			// Since Go 1.23, Reset needs no Stop and drain first: no value
			// from before it is received after it.
			quietT.Reset(quiet)
		case <-quietC:
			flush()
		case <-maxC:
			flush()
		}
	}
}
