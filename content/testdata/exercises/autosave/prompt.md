A web-based document editor sends the whole document to `Autosave` after every edit. Saving on every keystroke would swamp the storage service, so `Autosave` waits for the user to pause, but it must not wait for ever for someone who never does.

## Your task
There is a bug in `Autosave`. Fix it so it meets the requirements below, keeping a single goroutine.

## Requirements
- Unsaved edits are saved `quiet` after the most recent edit, or **`maxDelay` after the first edit not yet saved**, whichever comes first. `save` is given the latest document.
- After a save the document counts as saved; the next edit starts both clocks again.
- Nothing is saved twice, and nothing is saved while there are no unsaved edits.
- When `edits` is closed, anything unsaved is saved at once and `Autosave` returns; with nothing unsaved it returns without saving.
