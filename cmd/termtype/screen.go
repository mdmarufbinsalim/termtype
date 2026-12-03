package main

import (
	"fmt"
	"time"

	"github.com/mdmarufbinsalim/termtype/internal/typing"
)

const (
	colorRed   = "\x1b[31m"
	colorGreen = "\x1b[32m"
	colorRedBg = "\x1b[41m"
	colorReset = "\x1b[0m"
)

const countdownSeconds = 3

// showText prints an empty status line, then the text with the cursor at its start.
func showText(text string) {
	fmt.Print("\r\n" + text + "\r")
}

// showStatus rewrites the line above the text and puts the cursor back.
func showStatus(status string) {
	// save cursor, up one line, to column 1, clear line, print, restore cursor
	fmt.Print("\x1b7\x1b[1A\r\x1b[2K" + status + "\x1b8")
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

func timerText(session *typing.Session) string {
	return fmt.Sprintf("Time: %.1fs  WPM: %.0f", session.Elapsed().Seconds(), session.WPM())
}

// drawChange updates the text line to match what just happened.
func drawChange(session *typing.Session, c change) {
	switch c {
	case erased:
		// step back, restore the original character, step back again
		fmt.Printf("\b%c\b", session.Current())
	case typedCorrect, typedWrong:
		char := session.Target[session.Pos-1]
		color := colorGreen
		if c == typedWrong {
			color = colorRed
			if char == ' ' {
				color = colorRedBg // red text would be invisible on a space
			}
		}
		fmt.Printf("%s%c%s", color, char, colorReset)
	}
}

func showResults(session *typing.Session) {
	fmt.Print("\r\n")
	fmt.Printf("WPM: %.0f  Accuracy: %.1f%%  Mistakes: %d  Time: %.1fs\r\n",
		session.WPM(), session.Accuracy(), session.Mistakes, session.Elapsed().Seconds())
}
