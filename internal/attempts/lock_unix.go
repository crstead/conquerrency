//go:build unix

package attempts

import (
	"errors"
	"os"
	"syscall"
)

// Lock takes an exclusive lock on the log, so only one session uses it at
// a time; ErrLocked if another holds it. Hold it for the life of the
// process: the kernel releases a flock when its process dies, so a lock
// is never left behind.
func (l *Log) Lock() (release func(), err error) {
	f, err := os.OpenFile(l.lockPath(), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrLocked
		}
		return nil, err
	}
	return func() { f.Close() }, nil
}
