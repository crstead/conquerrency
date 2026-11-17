// Package shell implements the conq session shell.
package shell

import (
	"fmt"
	"io"
)

// Splash is the logo shown when the shell starts.
const Splash = `  ____   ___   _   _   ___   _   _  _____  ____   ____   _____  _   _   ____ __   __
 / ___| / _ \ | \ | | / _ \ | | | || ____||  _ \ |  _ \ | ____|| \ | | / ___|\ \ / /
| |    | | | ||  \| || | | || | | ||  _|  | |_) || |_) ||  _|  |  \| || |     \ V /
| |___ | |_| || |\  || |_| || |_| || |___ |  _ < |  _ < | |___ | |\  || |___   | |
 \____| \___/ |_| \_| \__\_\ \___/ |_____||_| \_\|_| \_\|_____||_| \_| \____|  |_|

                     /|
                    / |________________________________________________
            (O)====|  |_________________________________________________>
                    \ |
                     \|

                            conquer concurrency in Go
`

// PrintSplash writes the logo to w.
func PrintSplash(w io.Writer) {
	fmt.Fprint(w, Splash)
}
