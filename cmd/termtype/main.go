// Command termtype is a typing test that runs in the terminal.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/mdmarufbinsalim/termtype/internal/texts"
	"github.com/mdmarufbinsalim/termtype/internal/typing"
	"golang.org/x/term"
)

func main() {
	// Load the text before raw mode, so an error here prints normally.
	text, err := texts.Random()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to load practice text:", err)
		os.Exit(1)
	}

	fd := int(os.Stdin.Fd())

	oldState, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to enter raw mode:", err)
		os.Exit(1)
	}
	defer term.Restore(fd, oldState)

	session := typing.Session{Target: text}
	showText(session.Target)

	// Read keys in the background, so the timer can update while idle.
	keys := make(chan byte)
	go readKeys(keys)

	if !countdown(keys) {
		fmt.Print("\r\n")
		return
	}

	session.Start()
	showStatus(timerText(&session))

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for !session.Done() {
		select {
		case <-ticker.C:
			showStatus(timerText(&session))

		case key, open := <-keys:
			if !open || key == keyCtrlC {
				fmt.Print("\r\n")
				return
			}
			drawChange(&session, handleKey(&session, key))
		}
	}

	showStatus(timerText(&session))
	showResults(&session)
}
