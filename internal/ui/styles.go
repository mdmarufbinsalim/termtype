package ui

// A green phosphor palette. Each style starts from a reset (0).
const (
	styleReset  = "\x1b[0m"
	styleDim    = "\x1b[0;2;32m"
	styleGreen  = "\x1b[0;32m"
	styleBright = "\x1b[0;1;92m"
	styleAmber  = "\x1b[0;1;93m"
	styleWrong  = "\x1b[0;1;97;41m" // white on red, so wrong spaces show too
	styleCursor = "\x1b[0;1;30;102m"
	styleWord   = "\x1b[0;4;92m" // underlined: the word being typed
)

const (
	screenWidth = 76
	textWidth   = screenWidth - 6 // inside the frame and its padding
)
