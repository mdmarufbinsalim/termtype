package main

import (
	"os"
	"time"

	"github.com/mdmarufbinsalim/termtype/internal/typing"
	"github.com/mdmarufbinsalim/termtype/internal/ui"
)

const (
	keyCtrlC     = 0x03
	keyEnter     = '\r' // raw mode sends \r, not \n
	keyEscape    = 0x1b
	keyBackspace = 0x7f
)

const countdownSeconds = 3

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

// countdown ignores typing until it ends. It returns false if the user quits.
func countdown(keys <-chan byte) bool {
	for left := countdownSeconds; left > 0; left-- {
		ui.ShowCountdown(left)

		second := time.After(time.Second)
		for waiting := true; waiting; {
			select {
			case <-second:
				waiting = false
			case key, open := <-keys:
				if !open || key == keyCtrlC {
					return false
				}
			}
		}
	}
	return true
}

// handleKey applies a key to the session. It draws nothing.
func handleKey(session *typing.Session, key byte) {
	switch {
	case key == keyBackspace:
		session.Back()
	case !session.Full():
		// Once full with mistakes left, only Backspace helps.
		session.Type(key)
	}
}

// waitForExit blocks until Enter or Ctrl+C, so stray typing doesn't close the screen.
func waitForExit(keys <-chan byte) {
	for key := range keys {
		if key == keyEnter || key == keyCtrlC {
			return
		}
	}
}
