// Package ctxread makes a blocking read cancellable.
package ctxread

import (
	"context"
	"net"
)

// Read does one conn.Read(buf), but returns early with ctx.Err() if ctx
// ends first. conn is left with no read deadline.
func Read(ctx context.Context, conn net.Conn, buf []byte) (int, error) {
	return 0, nil
}
