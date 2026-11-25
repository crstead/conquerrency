//go:build !unix

package attempts

// Lock does nothing off unix: there's no flock.
func (l *Log) Lock() (release func(), err error) {
	_ = l.lockPath()
	return func() {}, nil
}
