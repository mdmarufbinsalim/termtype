// Package ui draws the retro terminal interface. It reads no input and
// changes no session state.
//
// It is organized like a component tree:
//   - components.go and textbox.go hold reusable components, which are
//     functions that return a view and print nothing.
//   - each view_*.go file is one screen, built from those components.
//   - screen.go is the only place that writes to the terminal.
package ui

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"golang.org/x/term"
)

// line is one row of the screen. width is its visible length, without color codes.
type line struct {
	content string
	width   int
}

// view is a block of lines. Components and screens both return one.
type view []line

// stack places views on top of each other.
func stack(views ...view) view {
	return slices.Concat(views...)
}

// Enter switches to a separate screen and hides the cursor.
func Enter() {
	fmt.Print("\x1b[?1049h\x1b[?25l\x1b[2J")
}

// Leave brings back the cursor and the previous terminal contents.
func Leave() {
	fmt.Print(styleReset + "\x1b[?25h\x1b[?1049l")
}

// render replaces the terminal contents with a view, centered as one block.
func render(body view) {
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
	if full := stack(header(), body); len(full) < rows {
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
