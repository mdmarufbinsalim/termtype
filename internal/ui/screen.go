// Package ui draws the retro terminal interface. It reads no input and
// changes no session state.
package ui

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// A green phosphor palette. Each style starts from a reset (0).
const (
	styleReset  = "\x1b[0m"
	styleDim    = "\x1b[0;2;32m"
	styleGreen  = "\x1b[0;32m"
	styleBright = "\x1b[0;1;92m"
	styleAmber  = "\x1b[0;1;93m"
	styleWrong  = "\x1b[0;1;97;41m" // white on red, so wrong spaces show too
	styleCursor = "\x1b[0;1;30;102m"
)

const (
	screenWidth = 60
	textWidth   = screenWidth - 6 // inside the frame and its padding
)

// line is one row of the screen. width is its visible length, without color codes.
type line struct {
	content string
	width   int
}

func plain(style, text string) line {
	return line{content: style + text, width: len(text)}
}

// Enter switches to a separate screen and hides the cursor.
func Enter() {
	fmt.Print("\x1b[?1049h\x1b[?25l\x1b[2J")
}

// Leave brings back the cursor and the previous terminal contents.
func Leave() {
	fmt.Print(styleReset + "\x1b[?25h\x1b[?1049l")
}

// draw replaces the screen with the given lines, centered as one block.
func draw(body []line) {
	columns, rows, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		columns, rows = 80, 24
	}

	if columns < screenWidth {
		fmt.Print("\x1b[H\x1b[2J" + styleAmber + "Widen the terminal" + styleReset)
		return
	}
	margin := (columns - screenWidth) / 2

	// Leave out the logo if the terminal is too short for it.
	if full := append(header(), body...); len(full) < rows {
		body = full
	}

	var frame strings.Builder
	frame.WriteString("\x1b[H") // top left; overwriting avoids flicker
	for _, l := range body {
		padding := margin + (screenWidth-l.width)/2
		frame.WriteString("\x1b[2K")
		frame.WriteString(strings.Repeat(" ", padding))
		frame.WriteString(l.content)
		frame.WriteString(styleReset)
		frame.WriteString("\r\n")
	}
	frame.WriteString("\x1b[J") // clear anything left below
	fmt.Print(frame.String())
}

func header() []line {
	lines := []line{{}}
	for _, row := range bigText("TERMTYPE") {
		lines = append(lines, plain(styleBright, row))
	}
	return append(lines,
		plain(styleDim, "=-=-=-=-=-=  A  RETRO  TYPING  TEST  =-=-=-=-=-="),
		line{},
	)
}
