package main

import (
	"fmt"
	"os"
	"time"

	"github.com/mdmarufbinsalim/termtype/internal/typing"
	"golang.org/x/term"
)

const (
	keyCtrlC     = 0x03
	keyBackspace = 0x7f
)

const (
	colorRed   = "\x1b[31m"
	colorGreen = "\x1b[32m"
	colorRedBg = "\x1b[41m"
	colorReset = "\x1b[0m"
)

const countdownSeconds = 3

func main() {
	file_descriptor := int(os.Stdin.Fd())

	original_term_state, err := term.MakeRaw(file_descriptor)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to enter raw mode:", err)
		os.Exit(1)
	}
	defer term.Restore(file_descriptor, original_term_state)

	session := typing.Session{Target: "Hello, Pabon saha, How is it going?"}

	// The status line goes above the text, and the cursor waits on the text.
	fmt.Print("\r\n" + session.Target + "\r")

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
			handleKey(&session, key)
		}
	}

	showStatus(timerText(&session))
	fmt.Print("\r\n")
	fmt.Printf("WPM: %.0f  Accuracy: %.1f%%  Mistakes: %d  Time: %.1fs\r\n",
		session.WPM(), session.Accuracy(), session.Mistakes, session.Elapsed().Seconds())
}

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
		showStatus(fmt.Sprintf("Get ready: %d", left))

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

// showStatus rewrites the line above the text and puts the cursor back.
func showStatus(status string) {
	// save cursor, up one line, to column 1, clear line, print, restore cursor
	fmt.Print("\x1b7\x1b[1A\r\x1b[2K" + status + "\x1b8")
}

func timerText(session *typing.Session) string {
	return fmt.Sprintf("Time: %.1fs  WPM: %.0f", session.Elapsed().Seconds(), session.WPM())
}

func handleKey(session *typing.Session, key byte) {
	if key == keyBackspace {
		if session.Back() {
			// step back, restore the original character, step back again
			fmt.Printf("\b%c\b", session.Current())
		}
		return
	}

	// At the end with mistakes left: only Backspace helps.
	if session.Full() {
		return
	}

	expected := session.Current()
	color := colorGreen
	if !session.Type(key) {
		color = colorRed
		if expected == ' ' {
			color = colorRedBg // red text would be invisible on a space
		}
	}
	fmt.Printf("%s%c%s", color, expected, colorReset)
}
