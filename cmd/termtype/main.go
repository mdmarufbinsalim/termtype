// Command termtype is a typing test that runs in the terminal.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/mdmarufbinsalim/termtype/internal/texts"
	"github.com/mdmarufbinsalim/termtype/internal/typing"
	"github.com/mdmarufbinsalim/termtype/internal/ui"
	"golang.org/x/term"
)

func main() {
	// Load the text before raw mode, so an error here prints normally.
	text, err := texts.Random()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to load practice text:", err)
		os.Exit(1)
	}

	restoreConsole, err := enableColors()
	if err != nil {
		fmt.Fprintln(os.Stderr, "this console cannot show colors:", err)
		os.Exit(1)
	}
	defer restoreConsole()

	fd := int(os.Stdin.Fd())

	oldState, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to enter raw mode:", err)
		os.Exit(1)
	}
	defer term.Restore(fd, oldState)

	ui.Enter()
	defer ui.Leave()

	// Read keys in the background, so the timer can update while idle.
	keys := make(chan byte)
	go readKeys(keys)

	selected, ok := chooseOption(keys, "SELECT MODE", modeOptions)
	if !ok {
		return
	}
	if mode(selected) == multiPlayer {
		runMultiplayer(keys)
		return
	}

	session := typing.Session{Target: text}

	if !countdown(keys) {
		return
	}

	session.Start()
	ui.ShowTyping(&session)

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for !session.Done() {
		select {
		case <-ticker.C:
			ui.ShowTyping(&session)

		case key, open := <-keys:
			if !open || key == keyCtrlC {
				return
			}
			handleKey(&session, key)
			ui.ShowTyping(&session)
		}
	}

	ui.ShowResults(&session)
	waitForExit(keys)
}
