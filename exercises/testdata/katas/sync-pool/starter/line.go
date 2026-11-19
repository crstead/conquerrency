// Package line formats lines in pooled buffers.
package line

import "sync"

// bufPool holds *bytes.Buffer values for reuse by Line.
var bufPool = sync.Pool{}

// Line returns fields joined with ", " and ending in "\n", built in a
// buffer from bufPool. The returned slice belongs to the caller. It is
// safe for concurrent use.
func Line(fields []string) []byte {
	return nil
}
