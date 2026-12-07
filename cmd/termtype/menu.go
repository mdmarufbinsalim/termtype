package main

import "github.com/mdmarufbinsalim/termtype/internal/ui"

type mode int

const (
	singlePlayer mode = iota
	multiPlayer
)

// modeOptions are the labels, in the same order as the mode constants.
var modeOptions = []string{"SINGLE PLAYER", "MULTIPLAYER"}

// chooseOption shows a menu and lets the user pick with the arrow keys and
// Enter. It returns the index picked, or false if the user quits.
func chooseOption(keys <-chan byte, title string, options []string) (int, bool) {
	selected := 0
	ui.ShowMenu(title, options, selected)

	// An arrow key arrives as three bytes: Escape, '[' or 'O', then 'A' for
	// up or 'B' for down. Remember the previous two to recognize it.
	var first, second byte

	for key := range keys {
		arrow := first == keyEscape && (second == '[' || second == 'O')

		switch {
		case key == keyCtrlC:
			return 0, false
		case key == keyEnter:
			return selected, true
		case arrow && key == 'A':
			selected = max(0, selected-1)
		case arrow && key == 'B':
			selected = min(len(options)-1, selected+1)
		}

		first, second = second, key
		ui.ShowMenu(title, options, selected)
	}
	return 0, false
}
