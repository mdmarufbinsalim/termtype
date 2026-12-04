package main

import "github.com/mdmarufbinsalim/termtype/internal/ui"

type mode int

const (
	singlePlayer mode = iota
	multiPlayer
)

// menuOptions are the labels, in the same order as the mode constants.
var menuOptions = []string{"SINGLE PLAYER", "MULTIPLAYER"}

// chooseMode lets the user pick with the arrow keys and Enter. It returns false
// if the user quits.
func chooseMode(keys <-chan byte) (mode, bool) {
	selected := 0
	ui.ShowMenu(menuOptions, selected)

	// An arrow key arrives as three bytes: Escape, '[' or 'O', then 'A' for
	// up or 'B' for down. Remember the previous two to recognize it.
	var first, second byte

	for key := range keys {
		arrow := first == keyEscape && (second == '[' || second == 'O')

		switch {
		case key == keyCtrlC:
			return 0, false
		case key == keyEnter:
			return mode(selected), true
		case arrow && key == 'A':
			selected = max(0, selected-1)
		case arrow && key == 'B':
			selected = min(len(menuOptions)-1, selected+1)
		}

		first, second = second, key
		ui.ShowMenu(menuOptions, selected)
	}
	return 0, false
}
