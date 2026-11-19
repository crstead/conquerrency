// Package line formats lines in pooled buffers.
package line

import (
	"bytes"
	"sync"
)

// bufPool holds *bytes.Buffer values for reuse by Line.
var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

// Line returns fields joined with ", " and ending in "\n", built in a
// buffer from bufPool. The returned slice belongs to the caller. It is
// safe for concurrent use.
func Line(fields []string) []byte {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	for i, f := range fields {
		if i > 0 {
			buf.WriteString(", ")
		}
		buf.WriteString(f)
	}
	buf.WriteByte('\n')
	out := bytes.Clone(buf.Bytes())
	bufPool.Put(buf)
	return out
}
