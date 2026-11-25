package attempts

import "errors"

// ErrLocked: another process holds the log's lock.
var ErrLocked = errors.New("conq is already running in another terminal; close it first")

// lockPath is the lock file beside the log. The lock goes with the log,
// not the workspace root, because the log is the state every session
// shares wherever it's started; the workspace root is relative to the
// current directory, so locking it would miss two sessions started in
// different directories, both appending to the same log.
func (l *Log) lockPath() string { return l.path + ".lock" }
