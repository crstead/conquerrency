// Package ctxread makes a blocking read cancellable.
package ctxread

import (
	"context"
	"net"
	"time"
)

// Read does one conn.Read(buf), but returns early with ctx.Err() if ctx
// ends first. conn is left with no read deadline.
func Read(ctx context.Context, conn net.Conn, buf []byte) (int, error) {
	interrupted := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		conn.SetReadDeadline(time.Now())
		close(interrupted)
	})

	n, err := conn.Read(buf)
	if !stop() {
		// The AfterFunc has started: wait for it, then undo its deadline.
		<-interrupted
		conn.SetReadDeadline(time.Time{})
		return n, ctx.Err()
	}
	return n, err
}
