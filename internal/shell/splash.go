// Package shell implements the conq session shell.
package shell

import (
	"fmt"
	"io"
)

// Splash is the logo shown when the shell starts.
const Splash = `╭──── ╭───╮ ╷   ╷ ╭───╮ ╷   ╷ ╭──── ╭───╮ ╭───╮ ╭──── ╷   ╷ ╭──── ╷   ╷
│     │   │ │╲  │ │   │ │   │ │     │   │ │   │ │     │╲  │ │     │   │
│     │   │ │ ╲ │ │   │ │   │ ├───  ├───╯ ├───╯ ├───  │ ╲ │ │     ╰─┬─╯
│     │   │ │  ╲│ │  ╲│ │   │ │     │  ╲  │  ╲  │     │  ╲│ │       │
╰──── ╰───╯ ╵   ╵ ╰───╲ ╰───╯ ╰──── ╵   ╲ ╵   ╲ ╰──── ╵   ╵ ╰────   ╵

         /|
  o======|===============================================>
         \|

                      conquer concurrency in Go
`

// PrintSplash writes the logo to w.
func PrintSplash(w io.Writer) {
	fmt.Fprint(w, Splash)
}
