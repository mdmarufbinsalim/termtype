// The _windows.go ending means this file is built only for Windows.

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// enableColors makes the Windows console act on ANSI escape codes instead of
// printing them. Windows Terminal already does; the older console window needs
// to be asked. Call restore to put the console back as it was.
func enableColors() (restore func(), err error) {
	console := windows.Handle(os.Stdout.Fd())

	var mode uint32
	if err := windows.GetConsoleMode(console, &mode); err != nil {
		return nil, err
	}

	wanted := mode | windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	if err := windows.SetConsoleMode(console, wanted); err != nil {
		return nil, err
	}

	return func() { windows.SetConsoleMode(console, mode) }, nil
}
