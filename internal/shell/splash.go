// Package shell implements the conq session shell.
package shell

import (
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
)

// gopher is the knight gopher from the logo as pixel art, one letter per
// pixel (see gopherPalette; "." is transparent). Two pixel rows make one
// line of text, drawn with half blocks.
var gopher = []string{
	"..s.........................",
	"..sw.........kkkkkk.........",
	"..sw.......kkhhhhhhkk.......",
	"..sw.....kkhhhhhhhhhhkk.....",
	"..sw....khhhhhhhhhhhhhhk....",
	"..sw...khhhhhhhhhhhhhhhhk...",
	"..sw..kvvvvvvvvvvvvvvvvvvk..",
	"..sw..kcckkcccccccccckkcck..",
	"..sw..kcccckkcccccckkcccck..",
	"..sw..kccwwwwccccccwwwwcck..",
	"..sw..kccwwkkcccccckkwwcck..",
	"..sw..kccwwkkcccccckkwwcck..",
	".gggg.kcccwwcnnnnnncwwccck..",
	"..cccccccccccnnkknneeeeeeeee",
	"..cc.cccccccccnwwncedddaddde",
	"...ckppccccccccwwcceddaaadde",
	"...kpppccccccccccccedaaaaade",
	"..kppppccccccccccccedddaddde",
	"..kppppccccccccccccedadadade",
	".kpppppcccccccccccc.edadade.",
	".kpppppkccccccccccc..eddde..",
	".kkkkkk.kcccc..cccck..eee...",
	"........kwwwk..kwwwk........",
	".........kkk....kkk.........",
}

// gopherPalette is in 256-colour terms, like the rest of the palette.
var gopherPalette = map[byte]string{
	's': "253", // blade
	'g': "245", // hilt
	'h': "248", // helmet
	'v': "238", // visor
	'c': "44",  // gopher
	'w': "231", // eyes, teeth
	'k': "234", // pupils
	'n': "223", // snout, feet
	'p': "24",  // cape
	'e': "250", // shield rim
	'd': "17",  // shield
	'a': "231", // the shield's arrow
}

// PrintSplash writes the logo to w: on a terminal (styled), the knight
// gopher with the name beside it; otherwise just the name.
func PrintSplash(w io.Writer, styled bool) {
	if !styled {
		fmt.Fprintln(w, "conquerrency: conquer concurrency in Go")
		return
	}
	art := halfBlocks(gopher)
	beside := map[int]string{
		len(art)/2 - 1: lipgloss.NewStyle().Foreground(lipgloss.Color("44")).Bold(true).Render("conquerrency"),
		len(art) / 2:   mutedStyle.Render("conquer concurrency in Go"),
	}
	for i, l := range art {
		if t, ok := beside[i]; ok {
			l += "   " + t
		}
		fmt.Fprintln(w, "  "+l)
	}
}

// halfBlocks draws pixel rows two at a time: each character's foreground
// is the upper pixel and its background the lower one.
func halfBlocks(px []string) []string {
	var out []string
	for y := 0; y < len(px); y += 2 {
		var b strings.Builder
		for x := range len(px[y]) {
			top, bot := gopherPalette[px[y][x]], ""
			if y+1 < len(px) {
				bot = gopherPalette[px[y+1][x]]
			}
			switch {
			case top == "" && bot == "":
				b.WriteByte(' ')
			case bot == "":
				b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(top)).Render("▀"))
			case top == "":
				b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(bot)).Render("▄"))
			default:
				b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(top)).Background(lipgloss.Color(bot)).Render("▀"))
			}
		}
		out = append(out, b.String())
	}
	return out
}
