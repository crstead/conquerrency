// Package shell implements the conq session shell.
package shell

import (
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
)

// titleFont is a bold pixel font for the name: 5 pixels wide, 6 high with 2
// more for descenders ("#" is set, "." empty). Two pixel rows make one
// line of text, drawn with half blocks.
var titleFont = map[rune][8]string{
	'c': {".###.", "##..#", "##...", "##...", "##..#", ".###.", ".....", "....."},
	'o': {".###.", "##.##", "##.##", "##.##", "##.##", ".###.", ".....", "....."},
	'n': {"####.", "##.##", "##.##", "##.##", "##.##", "##.##", ".....", "....."},
	'q': {".####", "##.##", "##.##", "##.##", "##.##", ".####", "...##", "...##"},
	'u': {"##.##", "##.##", "##.##", "##.##", "##.##", ".####", ".....", "....."},
	'e': {".###.", "##.##", "#####", "##...", "##..#", ".###.", ".....", "....."},
	'r': {"##.##", "####.", "##...", "##...", "##...", "##...", ".....", "....."},
	'y': {"##.##", "##.##", "##.##", "##.##", "##.##", ".####", "...##", "####."},
}

const (
	name    = "conquerrency"
	tagline = "conquer concurrency in Go"
)

// titleColor is the gopher cyan of the logo.
var titleColor = lipgloss.Color("44")

// PrintSplash writes the title to w: on a terminal (styled) wide enough
// for it, the name in block letters over the tagline; otherwise one line.
func PrintSplash(w io.Writer, styled bool, width int) {
	art := blockText(name)
	if styled {
		fmt.Fprintln(w) // breathing room below the shell prompt that ran conq
	}
	if !styled || width < ansiWidth(art[0])+2 {
		if styled {
			fmt.Fprintln(w, lipgloss.NewStyle().Foreground(titleColor).Bold(true).Render(name)+"  "+mutedStyle.Render(tagline))
		} else {
			fmt.Fprintln(w, name+": "+tagline)
		}
		return
	}
	st := lipgloss.NewStyle().Foreground(titleColor)
	for _, l := range art {
		fmt.Fprintln(w, "  "+st.Render(l))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  "+mutedStyle.Render(tagline))
}

// blockText renders s in titleFont with half blocks: each character
// covers two pixel rows, upper and lower.
func blockText(s string) []string {
	var px [8]string
	for i, r := range s {
		for y := range px {
			if i > 0 {
				px[y] += "."
			}
			px[y] += titleFont[r][y]
		}
	}
	var out []string
	for y := 0; y < len(px); y += 2 {
		var b strings.Builder
		for x := range len(px[y]) {
			top, bot := px[y][x] == '#', px[y+1][x] == '#'
			switch {
			case top && bot:
				b.WriteString("█")
			case top:
				b.WriteString("▀")
			case bot:
				b.WriteString("▄")
			default:
				b.WriteByte(' ')
			}
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return out
}

// ansiWidth is the display width of a plain block-text line.
func ansiWidth(s string) int { return len([]rune(s)) }
