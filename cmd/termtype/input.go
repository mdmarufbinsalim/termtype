package main

import (
	"os"

	"github.com/mdmarufbinsalim/termtype/internal/typing"
)

const (
	keyCtrlC     = 0x03
	keyBackspace = 0x7f
)

// change describes what a key did to the session, so it can be drawn.
type change int

const (
	unchanged change = iota
	erased
	typedCorrect
	typedWrong
)

// readKeys sends each byte from stdin into keys, and closes it if reading fails.
func readKeys(keys chan<- byte) {
	defer close(keys)
	buffer := make([]byte, 1)
	for {
		if _, err := os.Stdin.Read(buffer); err != nil {
			return
		}
		keys <- buffer[0]
	}
}

// handleKey applies a key to the session. It draws nothing.
func handleKey(session *typing.Session, key byte) change {
	switch {
	case key == keyBackspace:
		if session.Back() {
			return erased
		}
		return unchanged
	case session.Full():
		// At the end with mistakes left: only Backspace helps.
		return unchanged
	case session.Type(key):
		return typedCorrect
	default:
		return typedWrong
	}
}
